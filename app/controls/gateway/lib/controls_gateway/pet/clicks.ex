# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Clicks do
  @moduledoc "Tallies extension acts and publishes one state frame per channel per interval."
  use GenServer

  alias ControlsGateway.{Metrics, Nats, Subjects}

  @tally_ms 500

  def start_link(_opts), do: GenServer.start_link(__MODULE__, nil, name: __MODULE__)

  def add(channel, %{act: name} = act) do
    Metrics.count("Pet/Act/#{name}")
    GenServer.cast(__MODULE__, {:add, channel, act})
  end

  @impl true
  def init(nil), do: {:ok, %{}}

  @impl true
  def handle_cast({:add, channel, act}, tally) do
    if map_size(tally) == 0, do: Process.send_after(self(), :publish, tally_ms())
    {:noreply, Map.update(tally, channel, %{act => 1}, &bump(&1, act))}
  end

  @impl true
  def handle_info(:publish, tally) do
    Enum.each(tally, &publish/1)
    {:noreply, %{}}
  end

  defp bump(acts, act), do: Map.update(acts, act, 1, &(&1 + 1))

  defp publish({channel, acts}) do
    frame = %{type: "pet", data: %{acts: Enum.map(acts, &counted/1)}}
    Nats.publish(Subjects.overlay_state(channel), frame)
  end

  defp counted({act, 1}), do: act
  defp counted({act, count}), do: Map.put(act, :count, count)

  defp tally_ms, do: Application.get_env(:controls_gateway, :pet_tally_ms, @tally_ms)
end
