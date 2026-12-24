# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Waits do
  @moduledoc "Per viewer wait between two acts of one kind, claimed atomically."
  use GenServer

  @table __MODULE__
  @sweep_ms 10_000

  def start_link(_opts), do: GenServer.start_link(__MODULE__, nil, name: __MODULE__)

  def claim(channel, viewer, %{id: id, wait: wait}) do
    key = {channel, viewer, id}
    now = now_ms()
    until = now + wait * 1_000

    if :ets.insert_new(@table, {key, until}),
      do: :ok,
      else: retake(key, now, until)
  end

  @impl true
  def init(nil) do
    :ets.new(@table, [:named_table, :public, :set, write_concurrency: true])
    Process.send_after(self(), :sweep, @sweep_ms)
    {:ok, nil}
  end

  @impl true
  def handle_info(:sweep, state) do
    :ets.select_delete(@table, [{{:_, :"$1"}, [{:"=<", :"$1", now_ms()}], [true]}])
    Process.send_after(self(), :sweep, @sweep_ms)
    {:noreply, state}
  end

  defp retake(key, now, until) do
    expired = [{{key, :"$1"}, [{:"=<", :"$1", now}], [{:const, {key, until}}]}]

    case :ets.select_replace(@table, expired) do
      1 -> :ok
      0 -> {:wait, remaining(key, now)}
    end
  end

  defp remaining(key, now) do
    case :ets.lookup(@table, key) do
      [{_key, until}] -> max(div(until - now + 999, 1_000), 1)
      [] -> 1
    end
  end

  defp now_ms, do: System.monotonic_time(:millisecond)
end
