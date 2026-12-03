// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tokensign_test

import (
	"crypto/mldsa"
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"ItsBagelBot/app/db/users/tokensign"

	"github.com/stretchr/testify/require"
)

// The vector files under testdata are shared byte for byte with the controls
// gateway (test/fixtures/users_vector_*). The token is signed from the seed
// below; ML-DSA signing is randomized, so the signature is checked by
// verification, not by reproduction. Change both sides together.
const (
	vectorSeed = "test-device-auth-seed-0123456789"
	vectorKID  = "test-2026-11-06"
)

func vectorPayload() tokensign.Payload {
	return tokensign.Payload{
		Iss: tokensign.Issuer, Aud: tokensign.Audience,
		Sub: "804932984", DeviceID: "11111111-1111-4111-8111-111111111111",
		GrantID: "22222222-2222-4222-8222-222222222222",
		Iat:     1800000000, Exp: 4102444800,
		Jti: "33333333-3333-4333-8333-333333333333",
	}
}

func vectorPublicKey(t *testing.T) *mldsa.PublicKey {
	t.Helper()
	raw, err := os.ReadFile("testdata/vector_public_key.b64")
	require.NoError(t, err)
	encoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	require.NoError(t, err)
	pub, err := mldsa.NewPublicKey(mldsa.MLDSA65(), encoded)
	require.NoError(t, err)
	return pub
}

func vectorToken(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/vector_token.txt")
	require.NoError(t, err)
	return strings.TrimSpace(string(raw))
}

func TestSignedTokenVerifiesAgainstCommittedPublicKey(t *testing.T) {
	signer, err := tokensign.NewSigner([]byte(vectorSeed), vectorKID)
	require.NoError(t, err)

	token, err := signer.Sign(vectorPayload())
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(token, "v2."))

	payload, err := tokensign.Verify(vectorPublicKey(t), token)
	require.NoError(t, err)
	require.Equal(t, vectorKID, payload.Kid)
	require.Equal(t, vectorPayload().Sub, payload.Sub)
}

func TestVerifyMatchesCommittedFixedVector(t *testing.T) {
	payload, err := tokensign.Verify(vectorPublicKey(t), vectorToken(t))
	require.NoError(t, err)
	require.Equal(t, vectorPayload().Sub, payload.Sub)
	require.Equal(t, vectorPayload().DeviceID, payload.DeviceID)
	require.Equal(t, vectorPayload().GrantID, payload.GrantID)
	require.Equal(t, vectorKID, payload.Kid)
}

func TestVerifyRejectsTamperedSignature(t *testing.T) {
	token := vectorToken(t)
	tampered := token[:len(token)-4] + "AAAA"
	_, err := tokensign.Verify(vectorPublicKey(t), tampered)
	require.Error(t, err)
}

func TestNewSignerRejectsWrongSeedSize(t *testing.T) {
	_, err := tokensign.NewSigner(make([]byte, 16), "kid")
	require.Error(t, err)
}

func TestNewSignerRejectsEmptyKID(t *testing.T) {
	_, err := tokensign.NewSigner(make([]byte, mldsa.PrivateKeySize), "")
	require.Error(t, err)
}
