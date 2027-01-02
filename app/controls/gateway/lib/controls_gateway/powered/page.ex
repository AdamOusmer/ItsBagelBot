# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Powered.Page do
  alias ControlsGateway.Http
  alias ControlsGateway.Powered.Assets

  @path Path.join(Assets.root(), "shell.html")
  @external_resource @path
  @html File.read!(@path)
  @version Base.encode16(:crypto.hash(:sha256, [@html, Assets.digest()]), case: :lower)
  @page String.replace(@html, "__OVERLAY_VERSION__", @version)

  @cdn "https://cdn.itsbagelbot.com"
  @policy "default-src 'none'; script-src 'self'; style-src 'self'; " <>
            "img-src 'self' #{@cdn}; media-src #{@cdn}; font-src 'self'; " <>
            "connect-src 'self'; base-uri 'none'; form-action 'none'; " <>
            "frame-ancestors "
  @dev_ancestors " http://localhost:* http://127.0.0.1:*"

  @headers %{
    "content-type" => "text/html; charset=utf-8",
    "cache-control" => "public, max-age=300",
    "referrer-policy" => "no-referrer",
    "x-content-type-options" => "nosniff"
  }

  def version, do: @version

  def reply(conn), do: send_page(conn, policy(), @headers)

  def reply_overlay(conn) do
    headers = Map.put(@headers, "cache-control", "no-store")

    if Regex.match?(~r/(?:^|&)fresh=[a-f0-9-]{36}(?:&|$)/, conn.query_string) do
      send_page(conn, overlay_policy(), headers, fresh_assets())
    else
      send_page(conn, overlay_policy(), headers)
    end
  end

  defp fresh_assets do
    nonce = Base.url_encode64(:crypto.strong_rand_bytes(16), padding: false)
    page = @page

    Regex.replace(~r{((?:src|href|content)="/powered/[^"]+)"}, page, fn _, url ->
      separator = if String.contains?(url, "?"), do: "&amp;", else: "?"
      url <> separator <> "fresh=" <> nonce <> ~s(")
    end)
  end

  def frame_ancestors, do: "https://dashboard.itsbagelbot.com" <> dev_ancestors()

  defp send_page(conn, policy, headers, body \\ @page) do
    headers = Map.put(headers, "content-security-policy", policy)
    Http.reply(conn, 200, headers, body)
  end

  defp overlay_policy do
    "default-src 'none'; script-src 'self'; style-src 'self'; " <>
      "img-src 'self' #{@cdn} https://static-cdn.jtvnw.net https://i.scdn.co; media-src #{@cdn}; " <>
      "font-src 'self' #{@cdn}; connect-src 'self'; " <>
      "base-uri 'none'; form-action 'none'; " <>
      "frame-ancestors " <> frame_ancestors()
  end

  defp policy, do: @policy <> frame_ancestors()

  defp dev_ancestors do
    if Application.get_env(:controls_gateway, :powered_dev_frame_ancestors, false),
      do: @dev_ancestors,
      else: ""
  end
end
