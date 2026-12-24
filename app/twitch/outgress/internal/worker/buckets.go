// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/domain/outgress"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/ratelimit"
)

const (
	chatCapacity      = 20.0
	chatModCapacity   = 100.0
	chatWindowSeconds = 30.0
)

const (
	systemGuardRetryMax        = 750 * time.Millisecond
	systemGuardActivationSlack = 25 * time.Millisecond
)

var (
	chatSpec    = ratelimit.NewSpec(chatCapacity, chatCapacity/chatWindowSeconds)
	chatModSpec = ratelimit.NewSpec(chatModCapacity, chatModCapacity/chatWindowSeconds)
)

func generalHelixRequests(payload *outgress.Message) (standard, shared ratelimit.Request) {
	identity := twitch.ResolveIdentity(twitch.ParseIdentity(payload.As), payload.Endpoint)
	return HelixRequests(identity, payload.BroadcasterID)
}

func HelixRequests(identity twitch.Identity, broadcasterID string) (standard, shared ratelimit.Request) {
	switch identity {
	case twitch.IdentityBot:
		shared = ratelimit.HelixBotRequest()
		standard = ratelimit.HelixBotStandardRequest()
	case twitch.IdentityBroadcaster:
		shared = ratelimit.HelixUserRequest(broadcasterID)
		standard = ratelimit.HelixUserStandardRequest(broadcasterID)
	default:
		shared = ratelimit.HelixAppRequest()
		standard = ratelimit.HelixAppStandardRequest()
	}
	return standard, shared
}

func (w *Worker) takeChat(ctx context.Context, broadcasterID string, isMod bool) error {
	spec := chatSpec
	if isMod {
		spec = chatModSpec
	}
	return w.take(ctx, spec.ForDynamicKey("ratelimit:chat:", "chat", broadcasterID))
}

func (w *Worker) takeGeneralHelix(ctx context.Context, payload *outgress.Message) error {
	standard, shared := generalHelixRequests(payload)
	if w.lane == LaneStandard {
		return w.takeOrdered(ctx, standard, shared)
	}
	return w.take(ctx, shared)
}

func (w *Worker) takeAppHelix(ctx context.Context) error {
	shared := ratelimit.HelixAppRequest()
	if w.lane == LaneStandard {
		return w.takeOrdered(ctx, ratelimit.HelixAppStandardRequest(), shared)
	}
	return w.take(ctx, shared)
}

func (w *Worker) takeSystemHelix(ctx context.Context) error {
	err := w.takeSystem(ctx, ratelimit.HelixSystemRequest())
	if !errors.Is(err, errRateLimitShared) {
		return err
	}
	return w.takeSystem(ctx, ratelimit.HelixAppRequest())
}

func (w *Worker) takeSystem(ctx context.Context, req ratelimit.Request) error {
	err := w.take(ctx, req)
	if !errors.Is(err, errRateLimitShared) {
		return err
	}
	return w.retrySystemAfterGuard(ctx, req)
}

func (w *Worker) retrySystemAfterGuard(ctx context.Context, req ratelimit.Request) error {
	wait, ok := systemGuardRetryDelay(w.limiter)
	if !ok {
		return errRateLimitShared
	}
	if err := utils.Sleep(ctx, wait); err != nil {
		return err
	}
	return w.take(ctx, req)
}

func systemGuardRetryDelay(manager ratelimit.Manager) (time.Duration, bool) {
	wait := ratelimit.GuardRetryAfter(manager)
	if wait <= 0 || wait > systemGuardRetryMax {
		return 0, false
	}
	wait += systemGuardActivationSlack
	if wait > systemGuardRetryMax {
		wait = systemGuardRetryMax
	}
	return wait, true
}

func (w *Worker) take(ctx context.Context, req ratelimit.Request) (result error) {
	started := time.Now()
	defer func() { recordStageDuration(ctx, stageLimiter, started, result != nil) }()
	allowed, err := w.limiter.Allow(ctx, req)
	if err != nil {
		return err
	}
	if !allowed {
		return errRateLimitShared
	}
	return nil
}

func (w *Worker) takeOrdered(ctx context.Context, first, shared ratelimit.Request) (result error) {
	started := time.Now()
	defer func() { recordStageDuration(ctx, stageLimiter, started, result != nil) }()
	denied, err := w.limiter.AllowOrdered(ctx, first, shared)
	if err != nil {
		return err
	}
	switch denied {
	case 0:
		return nil
	case 1:
		return errRateLimitFirst
	default:
		return errRateLimitShared
	}
}
