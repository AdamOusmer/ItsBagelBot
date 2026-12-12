// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package ratelimit

import (
	"context"
	"time"
)

type Manager interface {
	Allow(ctx context.Context, req Request) (bool, error)
	AllowOrdered(ctx context.Context, first, second Request) (uint8, error)
}

func GuardRetryAfter(manager Manager) time.Duration {
	type guardReporter interface {
		GuardRetryAfter() time.Duration
	}
	reporter, ok := manager.(guardReporter)
	if !ok {
		return 0
	}
	return reporter.GuardRetryAfter()
}

var _ Manager = (*Limiter)(nil)

var (
	helixApp  = NewSpec(700, 700.0/60.0)
	helixUser = NewSpec(800, 800.0/60.0)
)

func HelixAppRequest() Request { return helixApp.ForKey("ratelimit:helix:app") }

func HelixBotRequest() Request { return helixUser.ForKey("ratelimit:helix:user:bot") }

func HelixUserRequest(broadcasterID string) Request {
	return helixUser.ForDynamicKey("ratelimit:helix:user:", "helix:user", broadcasterID)
}
