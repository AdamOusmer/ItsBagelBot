# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlays.Usage do
  @moduledoc "Reports overlay usage to the overlays service, one core NATS notice per event."

  alias ControlsGateway.{Metrics, Subjects}
  alias Platform.Cache
  alias Platform.Nats.Planes

  @shown :overlay_shown
  @shown_ms 300_000
  @capacity 4_096
  @tts %{section: "tts", kind: "tts", variant: "-"}

  def child_spec(_opts),
    do: Cache.child_spec(name: @shown, ttl_ms: @shown_ms, capacity: @capacity)

  def tts, do: @tts

  def opened(%{user_id: user_id, usage: usage} = state) do
    publish("opened", state, 0)
    owner = self()

    spawn(fn ->
      ref = Process.monitor(owner)

      receive do
        {:DOWN, ^ref, :process, _pid, _reason} -> closed(%{user_id: user_id, usage: usage})
      end
    end)
  end

  def active(state, seconds), do: publish("active", state, seconds)

  def closed(state), do: publish("closed", state, 0)

  def shown(overlay) do
    {:ok, _} =
      Cache.get_or_load(@shown, overlay.overlay_id, fn ->
        publish("shown", overlay, 0)
        {:ok, true}
      end)

    :ok
  end

  defp publish(event, %{user_id: user_id, usage: %{} = usage}, seconds) do
    body = Jason.encode!(Map.merge(usage, %{event: event, user_id: user_id, seconds: seconds}))

    case Planes.connection(:jetstream) do
      %Planes{} = hub -> Planes.publish(hub, Subjects.overlay_usage(), body)
      nil -> Metrics.count("Usage/NotConnected")
    end
  end

  defp publish(_event, _state, _seconds), do: :ok
end
