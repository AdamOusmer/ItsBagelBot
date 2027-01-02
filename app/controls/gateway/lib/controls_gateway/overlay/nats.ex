# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlay.Nats do
  alias ControlsGateway.OverlayRequest
  alias ControlsGateway.Overlays.Protocol
  alias ControlsGateway.Tts.Session
  alias Platform.Cache
  alias Platform.Nats.Planes

  @resolve "rpc.internal.projector.overlays.resolve"
  @cache :overlay_resolve

  def resolve(hash), do: lookup(hash, %{token_hash: hash}, :unknown_token)

  # The key must match overlaysrpc.OwnerKey, or invalidations stop reaching this cache.
  def resolve_owner(user_id, template) do
    body = %{user_id: Integer.to_string(user_id), template: template}
    lookup("owner:#{user_id}:#{template}", body, :no_overlay)
  end

  defp lookup(key, body, missing) do
    case Cache.get_or_load(@cache, key, fn -> fetch(body) end) do
      {:ok, :not_found} -> {:not_found, missing}
      {:ok, overlay} -> {:ok, overlay}
      {:error, reason} -> {:unavailable, reason}
    end
  end

  defp fetch(body) do
    case OverlayRequest.request(&Planes.request/1, @resolve, body) do
      {:ok, %{"code" => "not_found"}} -> {:ok, :not_found}
      {:ok, %{"code" => code} = reply} when code not in [nil, ""] -> unavailable(reply)
      {:ok, reply} -> overlay(reply)
      other -> unavailable(other)
    end
  end

  def check(session) do
    case resolve(session.token_hash) do
      {:ok, %{allowed: false}} ->
        {:denied, :alpha_required}

      {:ok, %{document: document} = overlay} ->
        if supported?(document), do: {:ok, overlay}, else: {:denied, :not_found}

      {:not_found, _reason} ->
        {:denied, :not_found}

      {:unavailable, _reason} ->
        :unavailable
    end
  end

  defp supported?(%{"kind" => "system", "template" => template} = document),
    do: Protocol.template?(template) or ControlsGateway.Chat.wanted?(document)

  defp supported?(document), do: ControlsGateway.Chat.wanted?(document)

  defp overlay(reply) do
    with %{
           "user_id" => user_id,
           "overlay_id" => id,
           "generation" => generation,
           "revision" => revision,
           "allowed" => allowed,
           "premium" => premium
         } <- reply,
         true <- Session.valid_user_id?(user_id),
         true <- Session.valid_identity?(id, generation),
         true <- is_integer(revision),
         true <- Enum.all?([allowed, premium], &is_boolean/1),
         {:ok, document} <- document(allowed, reply["document"]) do
      {:ok,
       %{
         user_id: user_id,
         overlay_id: id,
         generation: generation,
         revision: revision,
         allowed: allowed,
         document: document,
         premium: premium,
         usage: usage(reply["usage"])
       }}
    else
      _ -> {:error, :invalid_reply}
    end
  end

  defp document(true, %{} = document), do: {:ok, document}
  defp document(false, _document), do: {:ok, nil}
  defp document(_allowed, _document), do: :error

  defp usage(%{"section" => section, "kind" => kind, "variant" => variant}),
    do: %{section: section, kind: kind, variant: variant}

  defp usage(_usage), do: nil

  defp unavailable(reason), do: {:error, Platform.LogFormatter.reason(reason)}
end
