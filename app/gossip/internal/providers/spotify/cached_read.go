// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/pkg/codec"
)

type readPlan struct {
	key      string
	ttl      time.Duration
	log      string
	fallback string
	failure  func(string) any
	fetch    func(context.Context, accessToken) (any, error)
}

func (p *api) cachedRead(ctx context.Context, broadcaster string, plan readPlan) any {
	creds, msg := p.connection(ctx, broadcaster)
	if msg != "" {
		return plan.failure(msg)
	}
	b, err := core.CachedBytes(ctx, p.cache, plan.key, nil, func(ctx context.Context) ([]byte, time.Duration, error) {
		tok, msg := p.connectedToken(ctx, broadcaster, creds)
		if msg != "" {
			reply, err := codec.Marshal(plan.failure(msg))
			return reply, 0, err
		}
		return plan.build(ctx, tok)
	})
	if err != nil {
		return plan.failure(p.fetchFailed(plan.log, plan.fallback, err))
	}
	return codec.RawMessage(b)
}

func (plan readPlan) build(ctx context.Context, tok accessToken) ([]byte, time.Duration, error) {
	b, ttl, _, err := core.BuildReplyWithMapper(ctx, plan.ttl, negativeTTL,
		func(ctx context.Context) (any, error) { return plan.fetch(ctx, tok) }, plan.failure, spotifyFriendlyError)
	return b, ttl, err
}
