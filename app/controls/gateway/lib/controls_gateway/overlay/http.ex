# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlay.Http do
  require Logger

  alias ControlsGateway.Http
  alias ControlsGateway.Overlay.{Nats, Runtime, Sandbox, Session}
  alias ControlsGateway.Overlays.{Acks, Usage}
  alias ControlsGateway.Powered.Page

  @headers %{
    "cache-control" => "no-store",
    "referrer-policy" => "no-referrer",
    "x-content-type-options" => "nosniff"
  }
  @posts [:ack, :progress, :shown]

  def handle(%{method: "GET"} = conn, :page), do: Page.reply_overlay(conn)

  def handle(%{method: "GET"} = conn, :runtime),
    do: Runtime.reply(conn, conn.path_params["name"])

  def handle(%{method: "GET"} = conn, :sandbox),
    do: Sandbox.reply(conn, conn.path_params["widget"])

  def handle(%{method: "GET"} = conn, :doc), do: authorized(conn, :doc)

  def handle(%{method: "POST"} = conn, route) when route in @posts,
    do: authorized(conn, route)

  def handle(conn, route),
    do: Http.reply(conn, 405, Map.put(@headers, "allow", allowed(route)))

  defp allowed(route) when route in @posts, do: "POST"
  defp allowed(_route), do: "GET"

  defp authorized(conn, route) do
    case Session.read(conn) do
      {:ok, session} -> serve(route, conn, session)
      :error -> Http.reply(conn, 401, @headers)
    end
  end

  defp serve(route, conn, session) do
    case Nats.check(session) do
      {:ok, overlay} ->
        reply(route, conn, overlay)

      {:denied, reason} ->
        Logger.info("Overlay request refused", overlay_ref: session.ref, reason: reason)
        Http.json(conn, 403, @headers, %{reason: reason})

      :unavailable ->
        Http.reply(conn, 503, @headers)
    end
  end

  defp reply(:doc, conn, overlay) do
    Http.json(conn, 200, @headers, %{
      document: overlay.document,
      revision: overlay.revision,
      premium: overlay.premium
    })
  end

  defp reply(:ack, conn, overlay), do: Acks.ack(conn, overlay, @headers)
  defp reply(:progress, conn, overlay), do: Acks.progress(conn, overlay, @headers)

  defp reply(:shown, conn, overlay) do
    Usage.shown(overlay)
    Http.reply(conn, 204, @headers)
  end
end
