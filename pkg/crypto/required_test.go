// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package crypto_test

import (
	"testing"

	"ItsBagelBot/pkg/crypto"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestRequiredCryptoRefusesMissingKeyset(t *testing.T) {
	t.Setenv("TINK_KEYSET_PATH", "")
	require.PanicsWithValue(t, "missing required environment variable: TINK_KEYSET_PATH", func() {
		crypto.MustFromEnv(zap.NewNop())
	})
}
