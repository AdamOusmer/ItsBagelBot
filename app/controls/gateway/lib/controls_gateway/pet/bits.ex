# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Bits do
  @moduledoc "Queues a Bits snack on the overlay stream and answers only once it is stored."

  require Logger

  alias ControlsGateway.Metrics
  alias Platform.Nats.Planes

  @store_timeout_ms 2_000

  def publish(%{channel: channel, premium: premium}, receipt) do
    tier = if premium, do: "premium", else: "standard"
    headers = [{"Nats-Msg-Id", receipt.id} | Platform.NewRelic.trace_headers()]
    opts = [headers: headers, receive_timeout: @store_timeout_ms]
    message = {"overlays.#{tier}.pet.#{channel}", Jason.encode!(snack(receipt)), opts}

    case Planes.store(message) do
      :ok ->
        Metrics.count("Pet/Bits/#{receipt.sku}")

      {:error, reason} ->
        Logger.warning("Pet snack not stored", reason: Platform.LogFormatter.reason(reason))
        {:error, :unavailable}
    end
  end

  defp snack(receipt) do
    act = %{act: "snack", snack: receipt.sku, bits: receipt.bits, event_id: receipt.id}
    if receipt.by, do: Map.put(act, :by, receipt.by), else: act
  end
end
