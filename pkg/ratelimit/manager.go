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

const helixSystemReserve = 100.0

var (
	helixApp  = NewSpec(700, 700.0/60.0)
	helixUser = NewSpec(800, 800.0/60.0)

	helixSystem       = NewSpec(helixSystemReserve, helixSystemReserve/60.0)
	helixAppStandard  = helixApp.half()
	helixUserStandard = helixUser.half()
)

func (s Spec) half() Spec { return NewSpec(float64(s.capacity)/2, s.refillPerSec/2) }

func HelixAppRequest() Request { return helixApp.ForKey("ratelimit:helix:app") }

func HelixAppStandardRequest() Request {
	return helixAppStandard.ForKey("ratelimit:helix:app:standard")
}

func HelixSystemRequest() Request { return helixSystem.ForKey("ratelimit:helix:system") }

func HelixBotRequest() Request { return helixUser.ForKey("ratelimit:helix:user:bot") }

func HelixBotStandardRequest() Request {
	return helixUserStandard.ForKey("ratelimit:helix:user:bot:standard")
}

func HelixUserRequest(broadcasterID string) Request {
	return helixUser.ForDynamicKey("ratelimit:helix:user:", "helix:user", broadcasterID)
}

func HelixUserStandardRequest(broadcasterID string) Request {
	return helixUserStandard.ForDynamicKey("ratelimit:helix:user:standard:", "helix:user:standard", broadcasterID)
}
