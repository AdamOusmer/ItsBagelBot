# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Overlay.Session do
  alias ControlsGateway.{OverlayRequest, SignedCookie}

  @max_age 30 * 24 * 60 * 60

  def read(source) do
    with "Bearer " <> token <- authorization(source),
         {:ok, hash} <- OverlayRequest.hash_token(token) do
      {:ok,
       %{token_hash: hash, ref: binary_part(hash, 0, 12), exp: SignedCookie.now() + @max_age}}
    else
      _ -> :error
    end
  end

  defp authorization(%Plug.Conn{} = conn),
    do: conn |> Plug.Conn.get_req_header("authorization") |> List.first()

  defp authorization(req), do: :cowboy_req.header("authorization", req)
end
