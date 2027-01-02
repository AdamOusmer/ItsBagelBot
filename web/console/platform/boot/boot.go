// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package boot

import (
	"os"
	"strings"

	"go.laravel.com/config"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/env/conf"
)

func FatalIf(log *zap.Logger, err error, what string) {
	if err != nil {
		log.Error(what, zap.Error(err))
		os.Exit(1)
	}
}

func Subject(env *config.Env, subject conf.Subject) string {
	if value := strings.TrimSpace(env.String(subject.Key(), "")); value != "" {
		return value
	}
	return subject.Default()
}
