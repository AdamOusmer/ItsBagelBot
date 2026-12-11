# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlay.Session do
  alias ControlsGateway.{OverlayRequest, SignedCookie}

  @legacy_cookie "bb_o"
  @max_age 30 * 24 * 60 * 60
  @legacy_options [http_only: true, secure: true, same_site: "Lax", path: "/o", max_age: @max_age]

  def read(source) do
    case source |> authorization() |> bearer() do
      nil -> legacy(source)
      token -> token |> OverlayRequest.hash_token() |> session(SignedCookie.now() + @max_age)
    end
  end

  def put_legacy(conn, token_hash) do
    claims = %{"token_hash" => token_hash, "exp" => SignedCookie.now() + @max_age}
    SignedCookie.put(conn, @legacy_cookie, claims, @legacy_options)
  end

  defp legacy(source) do
    case SignedCookie.read(source, @legacy_cookie) do
      {:ok, %{"token_hash" => hash, "exp" => exp}} when is_binary(hash) ->
        session({:ok, hash}, exp)

      _ ->
        :error
    end
  end

  defp session({:ok, hash}, exp) when byte_size(hash) == 64,
    do: {:ok, %{token_hash: hash, ref: binary_part(hash, 0, 12), exp: exp}}

  defp session(_hash, _exp), do: :error

  defp authorization(%Plug.Conn{} = conn),
    do: conn |> Plug.Conn.get_req_header("authorization") |> List.first()

  defp authorization(req), do: :cowboy_req.header("authorization", req)

  defp bearer("Bearer " <> token), do: token
  defp bearer(_header), do: nil
end
