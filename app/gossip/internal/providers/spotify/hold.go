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

const (
	holdWithoutRetryAfter = 30 * time.Second

	denialStrikes   = 3
	denialHoldFirst = 5 * time.Minute
	denialHoldMax   = 6 * time.Hour
	denialMemory    = 24 * time.Hour
)

func holdKey(broadcaster string) string { return core.Key(providerName, "hold", broadcaster) }

func denialsKey(broadcaster string) string { return core.Key(providerName, "denials", broadcaster) }

type denials struct {
	Strikes int   `json:"strikes"`
	UntilMS int64 `json:"until_ms"`
}

// Every Web API call goes through do: a call that skips the hold extends Spotify's account lockout.
func (p *api) do(ctx context.Context, tok accessToken, r core.Request, out any) error {
	if err := p.admit(ctx, tok.broadcaster); err != nil {
		return err
	}
	r.Headers = bearerHeader(tok)
	err := p.http.Do(ctx, r, out)
	p.holdOnThrottle(ctx, tok.broadcaster, err)
	p.countDenial(ctx, tok.broadcaster, err)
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
	if _, err := p.cache.GetJSON(ctx, holdKey(broadcaster), &untilMS); err != nil {
		return err
	}
	if left := time.Until(time.UnixMilli(untilMS)); left > 0 {
		return &core.UpstreamError{Status: http.StatusTooManyRequests, Message: "Spotify hold", RetryAfter: left}
	}
	var d denials
	if _, err := p.cache.GetJSON(ctx, denialsKey(broadcaster), &d); err != nil {
		return err
	}
	if left := time.Until(time.UnixMilli(d.UntilMS)); left > 0 {
		return &core.UpstreamError{Status: http.StatusForbidden, RetryAfter: left}
	}
	return nil
}

func (p *api) countDenial(ctx context.Context, broadcaster string, err error) {
	var ue *core.UpstreamError
	switch {
	case err == nil:
		p.clearDenials(ctx, broadcaster)
	case errors.As(err, &ue) && ue.Status == http.StatusForbidden:
		p.strike(ctx, broadcaster)
	}
}

func (p *api) strike(ctx context.Context, broadcaster string) {
	var d denials
	if _, err := p.cache.GetJSON(ctx, denialsKey(broadcaster), &d); err != nil {
		p.log.Warn("spotify denial read failed", zap.String("broadcaster", broadcaster), zap.Error(err))
		return
	}
	d.Strikes++
	if d.Strikes >= denialStrikes {
		hold := denialHold(d.Strikes)
		d.UntilMS = time.Now().Add(hold).UnixMilli()
		p.log.Warn("spotify refused a channel repeatedly", zap.String("broadcaster", broadcaster), zap.Int("strikes", d.Strikes), zap.Duration("hold", hold))
	}
	if err := p.cache.SetJSON(ctx, denialsKey(broadcaster), d, denialMemory); err != nil {
		p.log.Warn("spotify denial write failed", zap.String("broadcaster", broadcaster), zap.Error(err))
	}
}

func denialHold(strikes int) time.Duration {
	hold := denialHoldFirst
	for range strikes - denialStrikes {
		hold = min(2*hold, denialHoldMax)
	}
	return hold
}

func (p *api) clearDenials(ctx context.Context, broadcaster string) {
	if err := p.cache.DelJSON(ctx, denialsKey(broadcaster)); err != nil {
		p.log.Warn("spotify denial clear failed", zap.String("broadcaster", broadcaster), zap.Error(err))
	}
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
