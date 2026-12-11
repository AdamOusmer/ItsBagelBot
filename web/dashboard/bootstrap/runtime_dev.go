//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bootstrap

import (
	laravel "go.laravel.com"

	"ItsBagelBot/web/dashboard/devruntime"
)

var buildServices = devruntime.Build

func applyRuntime(opts *laravel.Options) { devruntime.Apply(opts) }
