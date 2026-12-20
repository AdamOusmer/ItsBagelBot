# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Chat.Viewer do
  @fresh_ms 3_000

  @enforce_keys [:pid, :token]
  defstruct [:pid, :token, pending: :idle]

  def broadcast(watchers, frame, now) do
    for {pid, viewer} <- watchers, into: %{} do
      {pid, offer(viewer, IO.iodata_to_binary(frame), now)}
    end
  end

  def offer(%{pending: :idle} = viewer, frame, _now), do: write(viewer, frame)

  def offer(viewer, frame, now) do
    %{viewer | pending: [{now, frame} | fresh(viewer.pending, now)]}
  end

  def written(%{token: token, pending: pending} = viewer, token, now) when is_list(pending) do
    case fresh(pending, now) do
      [] -> %{viewer | pending: :idle}
      items -> write(viewer, Enum.reverse(Enum.map(items, &elem(&1, 1))))
    end
  end

  def written(viewer, _token, _now), do: viewer

  defp fresh(items, now) do
    Enum.take_while(items, fn {timestamp, _} -> timestamp >= now - @fresh_ms end)
  end

  defp write(viewer, frames) do
    send(viewer.pid, {:chat, viewer.token, frames})
    %{viewer | pending: []}
  end
end
