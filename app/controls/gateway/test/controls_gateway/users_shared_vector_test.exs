# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.UsersSharedVectorTest do
  @moduledoc """
  Cross-service fixed vector for Users' tokensign package. The token and public
  key files are byte-identical to app/db/users/tokensign/testdata. Throwaway
  key: seed is "test-device-auth-seed-0123456789", not used anywhere else.
  ML-DSA signing is randomized, so the vector is verified, never reproduced.
  Regenerate both sides together if this ever changes.
  """
  # async: false: shares the :controls_gateway, :token_public_keys Application
  # env (global) with ControlsGateway.Token.VerifierTest.
  use ExUnit.Case, async: false

  alias ControlsGateway.Token.Verifier

  @fixtures Path.expand("../fixtures", __DIR__)
  @kid "test-2026-11-06"
  @public_key @fixtures
              |> Path.join("users_vector_public_key.b64")
              |> File.read!()
              |> String.trim()
              |> Base.decode64!()
  @token @fixtures |> Path.join("users_vector_token.txt") |> File.read!() |> String.trim()
  @seed "test-device-auth-seed-0123456789"

  setup do
    Application.put_env(:controls_gateway, :token_public_keys, %{@kid => @public_key})
    :ok
  end

  test "verifies the exact token Users produced, to the exact claims" do
    assert {:ok, claims} = Verifier.verify(@token)

    assert claims == %{
             sub: "804932984",
             device_id: "11111111-1111-4111-8111-111111111111",
             grant_id: "22222222-2222-4222-8222-222222222222",
             jti: "33333333-3333-4333-8333-333333333333",
             iat: 1_800_000_000,
             exp: 4_102_444_800
           }
  end

  test "rejects the Users vector with a tampered signature" do
    [v, payload, sig] = String.split(@token, ".")
    bad_sig = flip_last_byte(sig)
    assert Verifier.verify(Enum.join([v, payload, bad_sig], ".")) == {:error, :bad_signature}
  end

  test "rejects a token signed by the same key with the wrong audience" do
    claims = %{
      "kid" => @kid,
      "iss" => "itsbagelbot-users",
      "aud" => "some-other-service",
      "sub" => "804932984",
      "device_id" => "11111111-1111-4111-8111-111111111111",
      "grant_id" => "22222222-2222-4222-8222-222222222222",
      "iat" => 1_800_000_000,
      "exp" => 4_102_444_800,
      "jti" => "33333333-3333-4333-8333-333333333333"
    }

    payload_b64 = claims |> Jason.encode!() |> Base.url_encode64(padding: false)
    message = "v2." <> payload_b64
    signature = :crypto.sign(:mldsa65, :none, message, {:seed, @seed})
    sig_b64 = Base.url_encode64(signature, padding: false)
    token = "v2." <> payload_b64 <> "." <> sig_b64

    assert Verifier.verify(token) == {:error, :wrong_audience}
  end

  defp flip_last_byte(b64) do
    bin = Base.url_decode64!(b64, padding: false)
    size = byte_size(bin) - 1
    <<head::binary-size(^size), last>> = bin
    Base.url_encode64(<<head::binary, Bitwise.bxor(last, 1)>>, padding: false)
  end
end
