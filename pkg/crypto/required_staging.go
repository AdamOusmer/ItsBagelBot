// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package crypto

import (
	"github.com/tink-crypto/tink-go/v2/aead"
	"github.com/tink-crypto/tink-go/v2/keyset"
	"go.uber.org/zap"
)

func MustFromEnv(log *zap.Logger) *Crypto {
	handle, err := keyset.NewHandle(aead.AES256GCMKeyTemplate())
	if err != nil {
		log.Fatal("failed to generate staging key", zap.Error(err))
	}
	primitive, err := aead.New(handle)
	if err != nil {
		log.Fatal("failed to initialize staging crypto", zap.Error(err))
	}
	return &Crypto{primitive: primitive}
}
