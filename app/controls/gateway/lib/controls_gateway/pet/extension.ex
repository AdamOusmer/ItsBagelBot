# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Pet.Extension do
  @moduledoc "Has outgress check what Twitch signed: a viewer's token and a Bits receipt."

  require Logger

  alias ControlsGateway.OverlayRequest
  alias Platform.Nats.Planes

  @viewer "rpc.outgress.extension.viewer"
  @receipt "rpc.outgress.extension.receipt"
  @jwt ~r/\A[\w-]+\.[\w-]+\.[\w-]+\z/

  def viewer(token) do
    with {:ok, reply} <- check(@viewer, token, :token) do
      {:ok, %{channel: reply["channel_id"], viewer: reply["viewer_id"]}}
    end
  end

  def receipt(token) do
    with {:ok, reply} <- check(@receipt, token, :request) do
      {:ok, %{id: reply["transaction_id"], sku: reply["sku"], by: reply["display_name"]}}
    end
  end

  defp check(subject, token, refusal) do
    if is_binary(token) and Regex.match?(@jwt, token),
      do: ask(subject, token, refusal),
      else: {:error, refusal}
  end

  defp ask(subject, token, refusal) do
    case OverlayRequest.request(&Planes.request/1, subject, %{token: token}) do
      {:ok, %{"code" => "forbidden"}} -> {:error, refusal}
      {:ok, %{"error" => _message}} -> unavailable(:refused)
      {:ok, reply} -> {:ok, reply}
      {:error, reason} -> unavailable(reason)
    end
  end

  defp unavailable(reason) do
    Logger.warning("Extension check unavailable", reason: Platform.LogFormatter.reason(reason))
    {:error, :unavailable}
  end
end
