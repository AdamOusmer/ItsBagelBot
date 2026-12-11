//go:build !dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing

import "go.laravel.com/routing"

func registerDemo(*routing.Router) {}
