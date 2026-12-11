// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview

import (
	"context"
	"time"

	"go.laravel.com/inertia"

	"ItsBagelBot/web/laravel-admin/services"
)

const auditPeek = 6

type panel struct {
	Value any  `json:"value"`
	OK    bool `json:"ok"`
}

type read func(context.Context) (any, error)

type reads struct {
	s       *services.Services
	actorID string
	days    int
}

func (p reads) accountStats(ctx context.Context) (any, error) {
	return p.s.UserStats(ctx, p.actorID)
}

func (p reads) enrollment(ctx context.Context) (any, error) {
	return p.s.UserEnrollment(ctx, p.actorID, p.days)
}

func (p reads) fleet(ctx context.Context) (any, error) {
	return p.s.ShardSnapshot(ctx)
}

func (p reads) trials(ctx context.Context) (any, error) {
	return p.s.TrialList(ctx)
}

func (p reads) health(ctx context.Context) (any, error) {
	return p.s.Health(ctx), nil
}

func (p reads) feed(ctx context.Context) (any, error) {
	return p.s.FeedBoard(ctx)
}

func (p reads) audit(ctx context.Context) (any, error) {
	return p.s.AuditList(ctx, auditPeek)
}

func (p reads) bot(ctx context.Context) (any, error) {
	status, err := p.s.TokenStatus(ctx, services.UserRef{ActorID: p.actorID, UserID: p.s.Config.Bot.UserID})
	return status.Present, err
}

func (p reads) giveawayAlerts(ctx context.Context) (any, error) {
	return p.s.GiveawayAlerts(ctx, p.actorID)
}

func deferred(fallback any, load read) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) (panel, error) {
		value, err := load(ctx)
		if err != nil {
			return panel{Value: fallback}, nil
		}
		return panel{Value: value, OK: true}, nil
	})
}

func gated(allowed bool, empty any, load read) read {
	if allowed {
		return load
	}
	return func(context.Context) (any, error) { return empty, nil }
}

func panelProps(p reads, can permissions) inertia.Props {
	hasBot := p.s.Config.Bot.UserID != ""
	return inertia.Props{
		"accountStats":   deferred(emptyStats(), p.accountStats),
		"enrollment":     deferred(emptyEnrollment(p.days, time.Now()), p.enrollment),
		"fleet":          deferred(services.EmptyShardSnapshot(), p.fleet),
		"trials":         deferred(emptyTrials(), gated(can.trials, emptyTrials(), p.trials)),
		"health":         deferred([]services.ServiceHealth{}, p.health),
		"feed":           deferred(emptyFeed(), p.feed),
		"audit":          deferred([]any{}, gated(can.audit, []any{}, p.audit)),
		"bot":            deferred(false, gated(hasBot, false, p.bot)),
		"giveawayAlerts": deferred([]any{}, gated(can.giveaways, []any{}, p.giveawayAlerts)),
	}
}
