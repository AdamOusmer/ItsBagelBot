# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Chat.Fanout do
  use GenServer

  alias ControlsGateway.{Metrics, Nats, Subjects}
  alias ControlsGateway.Chat.{Fact, Viewer}
  alias Platform.Nats.Planes

  @lanes [:premium, :standard, :moderation]
  @renew_ms 15_000
  @attach_ms 250
  @frame_open ~s(event: chat\ndata: {"items":[)
  @frame_close "]}\n\n"

  def start_link(_opts), do: GenServer.start_link(__MODULE__, nil, name: __MODULE__)

  def watch(channel, token), do: GenServer.cast(__MODULE__, {:watch, self(), channel, token})

  def unwatch, do: GenServer.cast(__MODULE__, {:unwatch, self()})

  def written(token), do: GenServer.cast(__MODULE__, {:written, self(), token})

  def attached? do
    GenServer.call(__MODULE__, :attached?)
  catch
    :exit, _reason -> false
  end

  @impl true
  def init(nil) do
    Process.flag(:message_queue_data, :off_heap)
    send(self(), :attach)
    Process.send_after(self(), :renew, renew_ms())

    {:ok,
     %{
       boot: Base.url_encode64(:crypto.strong_rand_bytes(12), padding: false),
       rev: 0,
       changed: false,
       conn: nil,
       channels: %{},
       pids: %{},
       sids: %{}
     }}
  end

  @impl true
  def handle_call(:attached?, _from, state) do
    subscribed = map_size(state.sids) == map_size(state.channels) * length(@lanes)
    {:reply, state.conn != nil and subscribed, state}
  end

  @impl true
  def handle_cast({:watch, pid, channel, token}, state),
    do: {:noreply, state |> drop(pid) |> join(pid, {channel, token})}

  def handle_cast({:unwatch, pid}, state), do: {:noreply, drop(state, pid)}

  def handle_cast({:written, pid, token}, state) do
    case state.pids do
      %{^pid => {_, channel}} ->
        updated =
          update_in(state.channels[channel].watchers[pid], &Viewer.written(&1, token, now_ms()))

        {:noreply, updated}

      _ ->
        {:noreply, state}
    end
  end

  @impl true
  def handle_info(:attach, %{conn: nil} = state),
    do: {:noreply, attach(state, Planes.connection(:jetstream))}

  def handle_info({:retry, pid, channel}, %{conn: %{pid: pid}} = state) do
    case state.channels do
      %{^channel => %{sids: sids}} when map_size(sids) < length(@lanes) ->
        {:noreply, state |> subscribe(channel) |> changed()}

      _ ->
        {:noreply, state}
    end
  end

  def handle_info(:changed, %{changed: true} = state), do: {:noreply, announce(state)}

  def handle_info(:renew, state) do
    Process.send_after(self(), :renew, renew_ms())
    {:noreply, renew(state)}
  end

  def handle_info({:msg, %{gnat: pid, sid: sid, body: body}}, %{conn: %{pid: pid}} = state) do
    case state.sids do
      %{^sid => lane} -> {:noreply, accept(state, lane, body)}
      _released -> {:noreply, state}
    end
  end

  def handle_info({:DOWN, _ref, :process, pid, _reason}, %{conn: %{pid: pid}} = state) do
    send(self(), :attach)
    channels = Map.new(state.channels, fn {channel, entry} -> {channel, %{entry | sids: %{}}} end)
    {:noreply, %{state | conn: nil, channels: channels, sids: %{}}}
  end

  def handle_info({:DOWN, _ref, :process, pid, _reason}, state), do: {:noreply, drop(state, pid)}

  def handle_info(_message, state), do: {:noreply, state}

  defp attach(state, nil) do
    Process.send_after(self(), :attach, @attach_ms)
    state
  end

  defp attach(state, %Planes{} = conn) do
    Process.monitor(conn.pid)

    state.channels
    |> Map.keys()
    |> Enum.reduce(%{state | conn: conn}, &subscribe(&2, &1))
    |> announce()
  end

  defp join(state, pid, {channel, token}) do
    viewer = %Viewer{pid: pid, token: token}
    state = %{state | pids: Map.put(state.pids, pid, {Process.monitor(pid), channel})}

    case state.channels do
      %{^channel => entry} ->
        put_channel(state, channel, %{entry | watchers: Map.put(entry.watchers, pid, viewer)})

      _unwatched ->
        state
        |> put_channel(channel, %{watchers: %{pid => viewer}, sids: %{}})
        |> subscribe(channel)
        |> changed()
    end
  end

  defp drop(state, pid) do
    case Map.pop(state.pids, pid) do
      {nil, _pids} ->
        state

      {{monitor, channel}, pids} ->
        Process.demonitor(monitor, [:flush])
        leave(%{state | pids: pids}, channel, pid)
    end
  end

  defp leave(state, channel, pid) do
    entry = Map.fetch!(state.channels, channel)
    watchers = Map.delete(entry.watchers, pid)

    if map_size(watchers) == 0,
      do: release(state, channel, Map.values(entry.sids)),
      else: put_channel(state, channel, %{entry | watchers: watchers})
  end

  defp release(state, channel, sids) do
    Enum.each(sids, &Planes.unsubscribe(state.conn, &1))

    changed(%{
      state
      | channels: Map.delete(state.channels, channel),
        sids: Map.drop(state.sids, sids)
    })
  end

  defp subscribe(%{conn: nil} = state, _channel), do: state

  defp subscribe(state, channel) do
    entry = Map.fetch!(state.channels, channel)
    missing = @lanes -- Map.keys(entry.sids)
    subscribe_lanes(state, channel, entry, missing)
  end

  defp subscribe_lanes(state, channel, entry, []), do: put_channel(state, channel, entry)

  defp subscribe_lanes(state, channel, entry, [lane | rest]) do
    case Planes.subscribe(state.conn, self(), Subjects.chat(lane, channel)) do
      {:ok, sid} ->
        state = %{state | sids: Map.put(state.sids, sid, {channel, lane})}
        entry = %{entry | sids: Map.put(entry.sids, lane, sid)}
        subscribe_lanes(state, channel, entry, rest)

      {:error, _reason} ->
        Metrics.count("Chat/SubscribeFailed")
        Process.send_after(self(), {:retry, state.conn.pid, channel}, @attach_ms)
        put_channel(state, channel, entry)
    end
  end

  defp put_channel(state, channel, entry),
    do: %{state | channels: Map.put(state.channels, channel, entry)}

  defp renew(%{channels: channels} = state) when map_size(channels) == 0, do: state
  defp renew(state), do: announce(state)

  defp changed(%{changed: true} = state), do: state

  defp changed(state) do
    send(self(), :changed)
    %{state | changed: true}
  end

  defp announce(%{conn: nil} = state), do: %{state | changed: false}

  defp announce(state) do
    rev = state.rev + 1
    channels = for {id, entry} <- state.channels, map_size(entry.sids) == length(@lanes), do: id
    lease = %{v: 1, rev: rev, channels: channels}
    Nats.publish(Subjects.chat_presence(state.boot), lease)
    %{state | rev: rev, changed: false}
  end

  defp accept(state, {channel, tier}, body) do
    if Fact.valid?(body, channel, tier) do
      frame = IO.iodata_to_binary([@frame_open, body, @frame_close])
      now = now_ms()
      Metrics.count("Chat/Items")

      update_in(state.channels[channel].watchers, fn watchers ->
        Map.new(watchers, fn {pid, viewer} -> {pid, Viewer.offer(viewer, frame, now)} end)
      end)
    else
      Metrics.count("Chat/Invalid")
      state
    end
  end

  defp now_ms, do: System.monotonic_time(:millisecond)
  defp renew_ms, do: Application.get_env(:controls_gateway, :chat_presence_ms, @renew_ms)
end
