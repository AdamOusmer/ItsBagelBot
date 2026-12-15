# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Chat.Viewer do
  alias ControlsGateway.Metrics

  @fresh_ms 3_000

  @enforce_keys [:pid, :token]
  defstruct [:pid, :token, pending: :idle]

  def offer(%{pending: :idle} = viewer, frame, _now), do: write(viewer, frame)

  def offer(viewer, frame, now) do
    queue = prune(viewer.pending, now - @fresh_ms)
    %{viewer | pending: :queue.in({now, frame}, queue)}
  end

  def written(%{token: token, pending: pending} = viewer, token, now) when pending != :idle do
    case :queue.to_list(prune(pending, now - @fresh_ms)) do
      [] -> %{viewer | pending: :idle}
      entries -> write(viewer, Enum.map(entries, &elem(&1, 1)))
    end
  end

  def written(viewer, _token, _now), do: viewer

  defp write(viewer, frames) do
    send(viewer.pid, {:chat, viewer.token, frames})
    %{viewer | pending: :queue.new()}
  end

  defp prune(queue, cutoff) do
    case :queue.out(queue) do
      {:empty, _} ->
        queue

      {{:value, {at, _}}, rest} when at < cutoff ->
        Metrics.count("Chat/Stale")
        prune(rest, cutoff)

      {{:value, entry}, rest} ->
        :queue.in_r(entry, rest)
    end
  end
end
