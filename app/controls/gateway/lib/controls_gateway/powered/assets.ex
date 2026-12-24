# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Powered.Assets do
  alias ControlsGateway.Http

  @root Path.expand("../../../../../../overlays", __DIR__)
  @pattern Path.join(@root, "{assets,base,kinds}/**")
  @symbols Path.expand("../../../../../../brand/motion/gif/symbol", __DIR__)
  @motion Enum.map(["standard-256.gif", "premium-256.gif"], &Path.join(@symbols, &1))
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
  @listing Path.wildcard(@pattern) ++ @motion
  @paths Enum.filter(@listing, &Map.has_key?(@types, Path.extname(&1)))

  for path <- @paths, do: @external_resource(path)

  cache = fn
    "assets/" <> _ -> "public, max-age=31536000, immutable"
    _module -> "public, max-age=300"
  end

  served = fn path ->
    if path in @motion, do: "assets/" <> Path.basename(path), else: Path.relative_to(path, @root)
  end

  @files Map.new(@paths, fn path ->
           name = served.(path)
           {name, {Map.fetch!(@types, Path.extname(path)), cache.(name), File.read!(path)}}
         end)

  @digest @files
          |> Enum.sort()
          |> Enum.map(fn {name, {_type, _cache, body}} -> [name, body] end)
          |> then(&:crypto.hash(:sha256, &1))

  def __mix_recompile__?, do: Path.wildcard(@pattern) ++ @motion != @listing

  def root, do: @root

  def digest, do: @digest

  def reply(conn, segments) do
    case Map.fetch(@files, Enum.join(segments, "/")) do
      {:ok, {type, cache, body}} ->
        headers = %{
          "content-type" => type,
          "cache-control" => cache,
          "x-content-type-options" => "nosniff"
        }

        Http.reply(conn, 200, headers, body)

      :error ->
        Http.reply(conn, 404, %{"cache-control" => "no-store"})
    end
  end
end
