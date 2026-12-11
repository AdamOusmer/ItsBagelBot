// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"errors"
	"net/http"
	"time"

	"ItsBagelBot/app/gossip/internal/core"

	"go.uber.org/zap"
)

const holdWithoutRetryAfter = 30 * time.Second

func holdKey(broadcaster string) string { return core.Key(providerName, "hold", broadcaster) }

// Every Web API call goes through do: a call that skips the hold extends Spotify's account lockout.
func (p *api) do(ctx context.Context, tok accessToken, r core.Request, out any) error {
	if err := p.admit(ctx, tok.broadcaster); err != nil {
		return err
	}
	r.Headers = bearerHeader(tok)
	err := p.http.Do(ctx, r, out)
	p.holdOnThrottle(ctx, tok.broadcaster, err)
	return err
}

func (p *api) admit(ctx context.Context, broadcaster string) error {
	if err := p.held(ctx, broadcaster); err != nil {
		return err
	}
	return p.buckets.WithKey("ratelimit:gossip:spotify:"+broadcaster).Enforce(ctx, p.limiter, true)
}

func (p *api) held(ctx context.Context, broadcaster string) error {
	var untilMS int64
	found, err := p.cache.GetJSON(ctx, holdKey(broadcaster), &untilMS)
	if err != nil || !found {
		return err
	}
	left := time.Until(time.UnixMilli(untilMS))
	if left <= 0 {
		return nil
	}
	return &core.UpstreamError{Status: http.StatusTooManyRequests, Message: "Spotify hold", RetryAfter: left}
}

func (p *api) holdOnThrottle(ctx context.Context, broadcaster string, err error) {
	var ue *core.UpstreamError
	if !errors.As(err, &ue) || ue.Status != http.StatusTooManyRequests {
		return
	}
	hold := ue.RetryAfter
	if hold <= 0 {
		hold = holdWithoutRetryAfter
	}
	until := time.Now().Add(hold).UnixMilli()
	if err := p.cache.SetJSON(ctx, holdKey(broadcaster), until, hold); err != nil {
		p.log.Warn("spotify hold write failed", zap.String("broadcaster", broadcaster), zap.Error(err))
	}
	p.log.Warn("spotify throttled a channel", zap.String("broadcaster", broadcaster), zap.Duration("hold", hold), zap.String("reason", ue.Message))
}
