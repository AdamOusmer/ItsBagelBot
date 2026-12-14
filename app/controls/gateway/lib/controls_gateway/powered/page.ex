# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Powered.Page do
  alias ControlsGateway.{Config, Http}
  alias ControlsGateway.Overlay.Runtime
  alias ControlsGateway.Powered.Assets

  @path Path.join(Assets.root(), "shell.html")
  @external_resource @path
  @html @path
        |> File.read!()
        |> String.replace("__OVERLAY_RUNTIME__", Runtime.path())

  @version Base.encode16(:crypto.hash(:sha256, [@html, Assets.digest()]), case: :lower)
  [head, tail] =
    @html
    |> String.replace("__OVERLAY_VERSION__", @version)
    |> :binary.split("__OVERLAY_SANDBOX__")

  @head head
  @tail tail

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

  def reply_overlay(conn),
    do: send_page(conn, overlay_policy(), Map.put(@headers, "cache-control", "no-store"))

  def frame_ancestors, do: "https://dashboard.itsbagelbot.com" <> dev_ancestors()

  defp send_page(conn, policy, headers) do
    headers = Map.put(headers, "content-security-policy", policy)
    Http.reply(conn, 200, headers, [@head, Config.sandbox_origin(), @tail])
  end

  defp overlay_policy do
    origin = Config.sandbox_origin()

    "default-src 'none'; script-src 'self'; style-src 'self'; " <>
      "img-src 'self' #{@cdn} https://static-cdn.jtvnw.net https://i.scdn.co; media-src #{@cdn}; " <>
      "font-src 'self' #{@cdn}; connect-src 'self' #{@cdn}; frame-src #{origin}; " <>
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
