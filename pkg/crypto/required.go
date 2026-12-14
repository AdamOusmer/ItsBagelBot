// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package crypto

import (
	"ItsBagelBot/pkg/env"

	"go.uber.org/zap"
)

func MustFromEnv(log *zap.Logger) *Crypto {
	path := env.MustGet(string(keysetPathEnv))
	return mustCrypto(loadKeysetFile(path, "crypto", false, log), log)
}
