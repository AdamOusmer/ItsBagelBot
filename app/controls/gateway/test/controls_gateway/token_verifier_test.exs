# Copyright (c) 2026 Adam Ousmer. All rights reserved.
# Proprietary. No license granted. See LICENSE.md.

defmodule ControlsGateway.Token.VerifierTest do
  # async: false: shares the :controls_gateway, :token_public_keys Application
  # env (global) with ControlsGateway.UsersSharedVectorTest.
  use ExUnit.Case, async: false

  alias ControlsGateway.TestSupport.TokenFixture
  alias ControlsGateway.Token.Verifier

  @legacy_ed25519_token "v1.eyJhdWQiOiJjb250cm9scy1nYXRld2F5IiwiZGV2aWNlX2lkIjoiMTExMTExMTEtMTExMS00MTExLTgxMTEtMTExMTExMTExMTExIiwiZXhwIjo0ODAwMDAwMDAwLCJncmFudF9pZCI6IjIyMjIyMjIyLTIyMjItNDIyMi04MjIyLTIyMjIyMjIyMjIyMiIsImlhdCI6MTgwMDAwMDAwMCwiaXNzIjoiaXRzYmFnZWxib3QtdXNlcnMiLCJqdGkiOiIzMzMzMzMzMy0zMzMzLTQzMzMtODMzMy0zMzMzMzMzMzMzMzMiLCJraWQiOiJ0ZXN0LTEiLCJzdWIiOiJ1c2VyLTAwMDEifQ.UMdKM3NAzNDZSNVUpAs34VY_HXDCjpdDp1cxg1QDYTVziQbiyo6KOoG7wK1ZIrk6B7R_lcm_xnC3lw5MH4GrCQ"

  defp put_key(public_key) do
    Application.put_env(:controls_gateway, :token_public_keys, %{"test" => public_key})
  end

  test "verifies a v2 token with an ML-DSA-65 key" do
    {public_key, private_key} = TokenFixture.keypair()
    put_key(public_key)
    token = TokenFixture.sign(private_key, TokenFixture.claims())

    assert String.starts_with?(token, "v2.")
    assert {:ok, %{sub: "user-1"}} = Verifier.verify(token)
  end

  test "rejects a flipped signature byte" do
    {public_key, private_key} = TokenFixture.keypair()
    put_key(public_key)

    [v, payload, sig] =
      private_key |> TokenFixture.sign(TokenFixture.claims()) |> String.split(".")

    assert Verifier.verify(Enum.join([v, payload, flip_last_byte(sig)], ".")) ==
             {:error, :bad_signature}
  end

  test "rejects a kid that maps to a non ML-DSA-65 key" do
    {_public_key, private_key} = TokenFixture.keypair()
    {ed_public_key, _} = :crypto.generate_key(:eddsa, :ed25519)
    put_key(ed_public_key)

    token = TokenFixture.sign(private_key, TokenFixture.claims())
    assert Verifier.verify(token) == {:error, :bad_signature}
  end

  test "rejects a legacy v1 Ed25519 token" do
    assert Verifier.verify(@legacy_ed25519_token) == {:error, :malformed}
  end

  test "rejects an unknown kid" do
    {_public_key, private_key} = TokenFixture.keypair()
    Application.put_env(:controls_gateway, :token_public_keys, %{})
    token = TokenFixture.sign(private_key, TokenFixture.claims())
    assert Verifier.verify(token) == {:error, :unknown_kid}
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
