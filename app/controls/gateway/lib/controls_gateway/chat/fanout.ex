# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Chat.Fanout do
  use GenServer

  alias ControlsGateway.{Metrics, Nats, Subjects}
  alias ControlsGateway.Chat.Fact
  alias Platform.Nats.Planes

  @lanes [:premium, :standard, :moderation]
  @renew_ms 15_000
  @attach_ms 250
  @frame_open ~s(event: chat\ndata: {"items":[)
  @frame_close "]}\n\n"

  def start_link(_opts), do: GenServer.start_link(__MODULE__, nil, name: __MODULE__)

  def watch(channel, token), do: GenServer.cast(__MODULE__, {:watch, self(), channel, token})

  def unwatch, do: GenServer.cast(__MODULE__, {:unwatch, self()})

  def attached? do
    GenServer.call(__MODULE__, :attached?)
  catch
    :exit, _reason -> false
  end

  @impl true
  def init(nil) do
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
  def handle_call(:attached?, _from, state), do: {:reply, state.conn != nil, state}

  @impl true
  def handle_cast({:watch, pid, channel, token}, state),
    do: {:noreply, state |> drop(pid) |> join(pid, {channel, token})}

  def handle_cast({:unwatch, pid}, state), do: {:noreply, drop(state, pid)}

  @impl true
  def handle_info(:attach, %{conn: nil} = state),
    do: {:noreply, attach(state, Planes.connection(:jetstream))}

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
    channels = Map.new(state.channels, fn {channel, entry} -> {channel, %{entry | sids: []}} end)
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
    state = %{state | pids: Map.put(state.pids, pid, {Process.monitor(pid), channel})}

    case state.channels do
      %{^channel => entry} ->
        put_channel(state, channel, %{entry | watchers: Map.put(entry.watchers, pid, token)})

      _unwatched ->
        state
        |> put_channel(channel, %{watchers: %{pid => token}, sids: []})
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
      do: release(state, channel, entry.sids),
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
    lanes =
      Map.new(@lanes, fn lane ->
        {:ok, sid} = Planes.subscribe(state.conn, self(), Subjects.chat(lane, channel))
        {sid, {channel, lane}}
      end)

    entry = %{Map.fetch!(state.channels, channel) | sids: Map.keys(lanes)}
    put_channel(%{state | sids: Map.merge(state.sids, lanes)}, channel, entry)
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
    lease = %{v: 1, rev: rev, channels: Map.keys(state.channels)}
    Nats.publish(Subjects.chat_presence(state.boot), lease)
    %{state | rev: rev, changed: false}
  end

  defp accept(state, {channel, tier}, body) do
    if Fact.valid?(body, channel, tier) do
      frame = IO.iodata_to_binary([@frame_open, body, @frame_close])
      watchers = Map.fetch!(state.channels, channel).watchers
      Enum.each(watchers, fn {pid, token} -> send(pid, {:chat, token, frame}) end)
      Metrics.count("Chat/Items")
    else
      Metrics.count("Chat/Invalid")
    end

    state
  end

  defp renew_ms, do: Application.get_env(:controls_gateway, :chat_presence_ms, @renew_ms)
end
