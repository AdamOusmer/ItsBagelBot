# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Awake do
  @moduledoc "Open pet pages heard on the presence feed, kept until they fall silent."
  use GenServer

  alias Platform.Nats.Planes

  @table __MODULE__
  @prefix "overlays.presence."
  @ttl_ms 75_000
  @sweep_ms 30_000
  @attach_ms 250

  def start_link(_opts), do: GenServer.start_link(__MODULE__, nil, name: __MODULE__)

  def awake?(user_id) do
    open = [{{{user_id, :_}, :"$1"}, [{:>, :"$1", now_ms()}], [true]}]
    :ets.select_count(@table, open) > 0
  end

  @impl true
  def init(nil) do
    :ets.new(@table, [:named_table, :protected, :ordered_set, read_concurrency: true])
    send(self(), :attach)
    Process.send_after(self(), :sweep, @sweep_ms)
    {:ok, %{conn: nil}}
  end

  @impl true
  def handle_info(:attach, %{conn: nil} = state),
    do: {:noreply, attach(state, Planes.connection(:jetstream))}

  def handle_info({:msg, %{topic: @prefix <> user_id, body: body}}, state) do
    record(Integer.parse(user_id), Jason.decode(body))
    {:noreply, state}
  end

  def handle_info({:DOWN, _ref, :process, pid, _reason}, %{conn: %{pid: pid}} = state) do
    Process.send_after(self(), :attach, @attach_ms)
    {:noreply, %{state | conn: nil}}
  end

  def handle_info(:sweep, state) do
    :ets.select_delete(@table, [{{:_, :"$1"}, [{:"=<", :"$1", now_ms()}], [true]}])
    Process.send_after(self(), :sweep, @sweep_ms)
    {:noreply, state}
  end

  def handle_info(_message, state), do: {:noreply, state}

  defp attach(state, %Planes{} = conn) do
    case Planes.subscribe(conn, self(), @prefix <> "*") do
      {:ok, _sid} ->
        Process.monitor(conn.pid)
        %{state | conn: conn}

      {:error, _reason} ->
        attach(state, nil)
    end
  end

  defp attach(state, nil) do
    Process.send_after(self(), :attach, @attach_ms)
    state
  end

  defp record({user_id, ""}, {:ok, %{"template" => "pet", "session" => session} = notice}),
    do: note({user_id, session}, notice["state"])

  defp record(_user_id, _notice), do: :ok

  defp note(key, "closed"), do: :ets.delete(@table, key)

  defp note(key, state) when state in ["open", "alive"],
    do: :ets.insert(@table, {key, now_ms() + ttl_ms()})

  defp note(_key, _state), do: :ok

  defp ttl_ms, do: Application.get_env(:controls_gateway, :pet_awake_ms, @ttl_ms)
  defp now_ms, do: System.monotonic_time(:millisecond)
end
