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

func denialKey(broadcaster string) string { return core.Key(providerName, "denial-hold", broadcaster) }

func strikesKey(broadcaster string, write bool) string {
	if write {
		return core.Key(providerName, "write-strikes", broadcaster)
	}
	return core.Key(providerName, "read-strikes", broadcaster)
}

type unsentWrite struct{ cause error }

func (e unsentWrite) Error() string { return e.cause.Error() }
func (e unsentWrite) Unwrap() error { return e.cause }

// Every Web API call goes through do: a call that skips the hold extends Spotify's account lockout.
func (p *api) do(ctx context.Context, tok accessToken, r core.Request, out any) error {
	if err := p.admit(ctx, tok.broadcaster); err != nil {
		p.logRefusal("spotify call not sent", r, err)
		if r.Method == http.MethodPost {
			return unsentWrite{err}
		}
		return err
	}
	r.Headers = bearerHeader(tok)
	err := p.http.Do(ctx, r, out)
	p.logRefusal("spotify call refused", r, err)
	p.holdOnThrottle(ctx, tok.broadcaster, err)
	p.countDenial(ctx, tok.broadcaster, r.Method == http.MethodPost, err)
	return err
}

func (p *api) logRefusal(what string, r core.Request, err error) {
	var ue *core.UpstreamError
	if errors.As(err, &ue) {
		p.log.Info(what, append(core.ErrorFields(err), zap.Duration("retry_after", ue.RetryAfter),
			zap.String("method", r.Method), zap.String("path", r.Path), zap.String("query", r.Query.Encode()))...)
	}
}

type backgroundRead struct{}

func (p *api) admit(ctx context.Context, broadcaster string) error {
	if err := p.held(ctx, broadcaster); err != nil {
		return err
	}
	reserve, _ := ctx.Value(backgroundRead{}).(int)
	return p.buckets.WithKey("ratelimit:gossip:spotify:"+broadcaster).EnforceWithReserve(ctx, p.limiter, reserve)
}

func (p *api) held(ctx context.Context, broadcaster string) error {
	var untilMS int64
	if _, err := p.cache.GetJSON(ctx, holdKey(broadcaster), &untilMS); err != nil {
		return err
	}
	if left := time.Until(time.UnixMilli(untilMS)); left > 0 {
		return &core.UpstreamError{Status: http.StatusTooManyRequests, Message: "Spotify hold", RetryAfter: left}
	}
	untilMS = 0
	if _, err := p.cache.GetJSON(ctx, denialKey(broadcaster), &untilMS); err != nil {
		return err
	}
	if left := time.Until(time.UnixMilli(untilMS)); left > 0 {
		return &core.UpstreamError{Status: http.StatusForbidden, RetryAfter: left}
	}
	return nil
}

func (p *api) countDenial(ctx context.Context, broadcaster string, write bool, err error) {
	key := strikesKey(broadcaster, write)
	var ue *core.UpstreamError
	switch {
	case err == nil:
		p.clearDenials(ctx, key)
	case errors.As(err, &ue) && ue.Status == http.StatusForbidden:
		save, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		if err := p.strike(save, denialCounter{key, broadcaster}); err != nil {
			p.log.Warn("spotify denial update failed", zap.Error(err))
		}
	}
}

type denialCounter struct{ key, broadcaster string }

func (p *api) strike(ctx context.Context, counter denialCounter) error {
	key, broadcaster := counter.key, counter.broadcaster
	strikes, err := p.cache.Increment(ctx, key, denialMemory)
	if err != nil || strikes < denialStrikes {
		return err
	}
	hold := denialHold(int(strikes))
	p.log.Warn("spotify refused a channel repeatedly", zap.String("broadcaster", broadcaster), zap.Int64("strikes", strikes), zap.Duration("hold", hold))
	return p.cache.ExtendCooldown(ctx, denialKey(broadcaster), hold)
}

func denialHold(strikes int) time.Duration {
	hold := denialHoldFirst
	for range strikes - denialStrikes {
		hold = min(2*hold, denialHoldMax)
	}
	return hold
}

func (p *api) clearDenials(ctx context.Context, keys ...string) {
	for _, key := range keys {
		if err := p.cache.DelJSON(ctx, key); err != nil {
			p.log.Warn("spotify denial clear failed", zap.Error(err))
		}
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
		ue.RetryAfter = hold
	}
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := p.cache.ExtendCooldown(save, holdKey(broadcaster), hold); err != nil {
		p.log.Warn("spotify hold write failed", zap.String("broadcaster", broadcaster), zap.Error(err))
	}
	p.log.Warn("spotify throttled a channel", zap.String("broadcaster", broadcaster), zap.Duration("hold", hold), zap.String("reason", ue.Message))
}
