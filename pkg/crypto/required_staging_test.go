// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package crypto_test

import (
	"testing"

	"ItsBagelBot/pkg/crypto"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestStagingUsesFreshInMemoryKeys(t *testing.T) {
	t.Setenv("TINK_KEYSET_PATH", "/missing/key.json")
	first := crypto.MustFromEnv(zap.NewNop())
	envelope, err := first.Pack([]byte("value"), []byte("users"))
	require.NoError(t, err)
	decoded, err := first.Unpack(envelope)
	require.NoError(t, err)
	require.Equal(t, "value", string(decoded))
	_, err = crypto.MustFromEnv(zap.NewNop()).Unpack(envelope)
	require.Error(t, err)
}
