# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Token.VerifierTest do
  # async: false: shares the :controls_gateway, :token_public_keys Application
  # env (global) with ControlsGateway.UsersSharedVectorTest.
  use ExUnit.Case, async: false

  alias ControlsGateway.TestSupport.TokenFixture
  alias ControlsGateway.Token.Verifier

  # Fixed Ed25519 (v1) vector: seed <<42, 42, ..., 42>> (32 bytes). v1 stays
  # accepted until no v1 token can be in flight; delete the v1 tests with it.
  @fixed_public_key Base.decode64!("GX9rI+FshTLGq8g4+s1ep4m+DHaykgM0A5v6iz02jWE=")
  @fixed_token "v1.eyJhdWQiOiJjb250cm9scy1nYXRld2F5IiwiZGV2aWNlX2lkIjoiMTExMTExMTEtMTExMS00MTExLTgxMTEtMTExMTExMTExMTExIiwiZXhwIjo0ODAwMDAwMDAwLCJncmFudF9pZCI6IjIyMjIyMjIyLTIyMjItNDIyMi04MjIyLTIyMjIyMjIyMjIyMiIsImlhdCI6MTgwMDAwMDAwMCwiaXNzIjoiaXRzYmFnZWxib3QtdXNlcnMiLCJqdGkiOiIzMzMzMzMzMy0zMzMzLTQzMzMtODMzMy0zMzMzMzMzMzMzMzMiLCJraWQiOiJ0ZXN0LTEiLCJzdWIiOiJ1c2VyLTAwMDEifQ.UMdKM3NAzNDZSNVUpAs34VY_HXDCjpdDp1cxg1QDYTVziQbiyo6KOoG7wK1ZIrk6B7R_lcm_xnC3lw5MH4GrCQ"

  setup do
    Application.put_env(:controls_gateway, :token_public_keys, %{"test-1" => @fixed_public_key})
    :ok
  end

  defp put_key(public_key) do
    Application.put_env(:controls_gateway, :token_public_keys, %{"test" => public_key})
  end

  test "v1 known-good vector verifies to the exact claims" do
    assert {:ok, claims} = Verifier.verify(@fixed_token)

    assert claims == %{
             sub: "user-0001",
             device_id: "11111111-1111-4111-8111-111111111111",
             grant_id: "22222222-2222-4222-8222-222222222222",
             jti: "33333333-3333-4333-8333-333333333333",
             iat: 1_800_000_000,
             exp: 4_800_000_000
           }
  end

  test "rejects a flipped v1 signature byte" do
    [v, payload, sig] = String.split(@fixed_token, ".")
    bad_sig = flip_last_byte(sig)
    assert Verifier.verify(Enum.join([v, payload, bad_sig], ".")) == {:error, :bad_signature}
  end

  test "v2 token verifies with an ML-DSA-65 key" do
    {public_key, private_key} = TokenFixture.keypair("v2")
    put_key(public_key)
    token = TokenFixture.sign(private_key, TokenFixture.claims(), "v2")

    assert String.starts_with?(token, "v2.")
    assert {:ok, %{sub: "user-1"}} = Verifier.verify(token)
  end

  test "rejects a flipped v2 signature byte" do
    {public_key, private_key} = TokenFixture.keypair("v2")
    put_key(public_key)

    [v, payload, sig] =
      private_key |> TokenFixture.sign(TokenFixture.claims()) |> String.split(".")

    assert Verifier.verify(Enum.join([v, payload, flip_last_byte(sig)], ".")) ==
             {:error, :bad_signature}
  end

  test "rejects a v2 token whose kid maps to an Ed25519-sized key" do
    {_public_key, private_key} = TokenFixture.keypair("v2")
    {ed_public_key, _} = TokenFixture.keypair("v1")
    put_key(ed_public_key)

    token = TokenFixture.sign(private_key, TokenFixture.claims(), "v2")
    assert Verifier.verify(token) == {:error, :bad_signature}
  end

  test "rejects a v1 token whose kid maps to an ML-DSA-65-sized key" do
    {_public_key, ed_private_key} = TokenFixture.keypair("v1")
    {mldsa_public_key, _} = TokenFixture.keypair("v2")
    put_key(mldsa_public_key)

    token = TokenFixture.sign(ed_private_key, TokenFixture.claims(), "v1")
    assert Verifier.verify(token) == {:error, :bad_signature}
  end

  test "rejects an unknown kid" do
    Application.put_env(:controls_gateway, :token_public_keys, %{})
    assert Verifier.verify(@fixed_token) == {:error, :unknown_kid}
  end

  test "rejects an expired token" do
    {public_key, private_key} = TokenFixture.keypair()
    put_key(public_key)

    claims = TokenFixture.claims(%{"exp" => System.system_time(:second) - 10})
    assert private_key |> TokenFixture.sign(claims) |> Verifier.verify() == {:error, :expired}
  end

  test "rejects the wrong audience" do
    {public_key, private_key} = TokenFixture.keypair()
    put_key(public_key)

    claims = TokenFixture.claims(%{"aud" => "some-other-service"})

    assert private_key |> TokenFixture.sign(claims) |> Verifier.verify() ==
             {:error, :wrong_audience}
  end

  test "rejects the wrong issuer" do
    {public_key, private_key} = TokenFixture.keypair()
    put_key(public_key)

    claims = TokenFixture.claims(%{"iss" => "someone-else"})

    assert private_key |> TokenFixture.sign(claims) |> Verifier.verify() ==
             {:error, :wrong_issuer}
  end

  test "ignores unknown fields in the payload" do
    {public_key, private_key} = TokenFixture.keypair()
    put_key(public_key)

    claims = TokenFixture.claims(%{"extra_field" => "ignored"})
    assert {:ok, _claims} = private_key |> TokenFixture.sign(claims) |> Verifier.verify()
  end

  test "rejects malformed tokens" do
    assert Verifier.verify("not-a-token") == {:error, :malformed}
    assert Verifier.verify("v3.a.b") == {:error, :malformed}
    assert Verifier.verify(123) == {:error, :malformed}
  end

  defp flip_last_byte(b64) do
    bin = Base.url_decode64!(b64, padding: false)
    size = byte_size(bin) - 1
    <<head::binary-size(^size), last>> = bin
    Base.url_encode64(<<head::binary, Bitwise.bxor(last, 1)>>, padding: false)
  end
end
