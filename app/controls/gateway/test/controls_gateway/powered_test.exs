# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.PoweredTest do
  use ControlsGateway.IntegrationCase, async: false

  alias ControlsGateway.TestSupport.HttpClient

  @overlays Path.expand("../../../../../overlays", __DIR__)
  @symbols Path.expand("../../../../../brand/motion/gif/symbol", __DIR__)
  @types %{
    ".LICENSE" => "text/plain; charset=utf-8",
    ".css" => "text/css; charset=utf-8",
    ".js" => "text/javascript; charset=utf-8",
    ".pet" => "application/octet-stream",
    ".gif" => "image/gif",
    ".webp" => "image/webp",
    ".ttf" => "font/ttf",
    ".woff2" => "font/woff2",
    ".svg" => "image/svg+xml"
  }
  @page_headers %{
    "content-type" => "text/html; charset=utf-8",
    "cache-control" => "public, max-age=300",
    "referrer-policy" => "no-referrer",
    "x-content-type-options" => "nosniff"
  }

  test "the page only runs scripts and styles from its own origin", %{http_port: port} do
    dashboard = "frame-ancestors https://dashboard.itsbagelbot.com"

    for {dev, ancestors} <- [
          {false, dashboard},
          {true, dashboard <> " http://localhost:* http://127.0.0.1:*"}
        ] do
      Application.put_env(:controls_gateway, :powered_dev_frame_ancestors, dev)
      on_exit(fn -> Application.delete_env(:controls_gateway, :powered_dev_frame_ancestors) end)

      assert %{status: 200, headers: headers, body: body} =
               HttpClient.request(port, "GET", "/powered")

      assert Map.take(headers, Map.keys(@page_headers)) == @page_headers
      refute body =~ ~r/<(script|style)>/

      assert headers["content-security-policy"] ==
               "default-src 'none'; script-src 'self'; style-src 'self'; " <>
                 "img-src 'self' https://cdn.itsbagelbot.com; " <>
                 "media-src https://cdn.itsbagelbot.com; font-src 'self'; " <>
                 "connect-src 'self'; base-uri 'none'; form-action 'none'; " <> ancestors
    end
  end

  test "the preview serves every file it links, its fonts and distinct tier logos", %{
    http_port: port
  } do
    assert %{status: 200, body: page} = HttpClient.request(port, "GET", "/powered?preview=1")

    served =
      for [path] <- Enum.uniq(Regex.scan(~r{/powered/[^"'\s)]+}, page)), into: %{} do
        type = Map.fetch!(@types, Path.extname(URI.parse(path).path))

        assert %{status: 200, body: body, headers: %{"content-type" => ^type}} =
                 HttpClient.request(port, "GET", path)

        {URI.parse(path).path, body}
      end

    logos = ~r{<img\b(?=[^>]*\bclass="logo")[^>]*\bsrc="([^"]+\.svg)"}
    assert [[standard], [premium]] = Regex.scan(logos, page, capture: :all_but_first)
    refute Map.fetch!(served, standard) == Map.fetch!(served, premium)

    css = served |> Map.fetch!("/powered/base/page.css")
    fonts = Regex.scan(~r{src:\s*url\(['"]?([^'")]+)}, css, capture: :all_but_first)
    assert fonts != []

    for [path] <- fonts do
      assert <<"wOF2", _::binary>> = Map.fetch!(served, path)
    end
  end

  test "only the shared overlay files are served, assets immutable", %{http_port: port} do
    modules =
      for path <- Path.wildcard(Path.join(@overlays, "{assets,base,kinds}/**/*.*")),
          do: {path, Path.relative_to(path, @overlays)}

    symbols =
      for tier <- ["standard", "premium"],
          do: {Path.join(@symbols, "#{tier}-256.gif"), "assets/#{tier}-256.gif"}

    for {path, name} <- modules ++ symbols do
      body = File.read!(path)
      type = Map.fetch!(@types, Path.extname(path))

      assert %{status: 200, body: ^body, headers: %{"content-type" => ^type} = headers} =
               HttpClient.request(port, "GET", "/powered/" <> name)

      assert headers["cache-control"] == expected_cache(name)
    end

    for name <- ["assets/missing.webp", "shell.html", "embed.go", "assets/..%2Fshell.html"] do
      assert %{status: 404} = HttpClient.request(port, "GET", "/powered/" <> name)
    end
  end

  test "wrong methods are refused with the allowed method", %{http_port: port} do
    for {method, path} <- [{"POST", "/powered"}, {"DELETE", "/powered/assets/standard.svg"}] do
      assert %{status: 405, headers: %{"allow" => "GET"}} = HttpClient.request(port, method, path)
    end
  end

  defp expected_cache("assets/" <> _), do: "public, max-age=31536000, immutable"
  defp expected_cache(_module), do: "public, max-age=300"
end
