// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strings"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/idempotency"
	"ItsBagelBot/pkg/monitor"

	"github.com/newrelic/go-agent/v3/newrelic"
	"go.uber.org/zap"
)

type boundHandler struct {
	*registeredHandler
	blocked error
}

func (p *Pipeline) dispatch(ctx context.Context, mctx *module.Context, intent commandIntent, emit module.Emit) {
	mctx.EffectScope, mctx.EffectOrdinal = "command", 0
	err := p.dispatchCommand(ctx, mctx, intent, emit)
	if err != nil {
		p.log.Error("command dispatch failed", module.BIDField(mctx.BroadcasterID), zap.Error(err))
		notice(ctx, err)
		idempotency.Fail(ctx, err)
		mctx.Failure = err
	}
}

func (p *Pipeline) runHandlers(ctx context.Context, views map[string]projection.ModuleView, emission *emitState, emit module.Emit) {
	mctx := emission.mctx
	route := p.registry.handlerRoute(emission)
	if route == nil || len(route.handlers) == 0 {
		return
	}
	stage := startStage(ctx, stageHandlers)
	p.ensureHandlerLocale(ctx, mctx)
	if route.alpha {
		p.loadAlpha(ctx, mctx)
	}
	ctx = p.prepareHandlerEffects(ctx, mctx, views, route)
	for i := range route.handlers {
		handler := &route.handlers[i]
		if !handler.bind(mctx, views) {
			continue
		}
		h := boundHandler{registeredHandler: handler, blocked: emission.err}
		p.runHandler(ctx, mctx, &h, emit)
	}
	endStageForError(stage, emission.err, "error")
}

func (r *Registry) handlerRoute(s *emitState) *eventRoute {
	if s.intent.plan != nil {
		return s.intent.plan.route
	}
	return r.byEvent[s.mctx.Env.Type]
}

func (p *Pipeline) loadAlpha(ctx context.Context, mctx *module.Context) {
	user, err := p.proj.User(ctx, mctx.BroadcasterID)
	if err != nil {
		p.log.Error("alpha lookup failed", module.BIDField(mctx.BroadcasterID), zap.Error(err))
		notice(ctx, err)
		idempotency.Fail(ctx, err)
		mctx.Failure = err
		return
	}
	mctx.Alpha = user.IsAlpha()
}

func (p *Pipeline) runHandler(ctx context.Context, mctx *module.Context, h *boundHandler, emit module.Emit) {
	if h.handle == nil {
		return
	}
	before := mctx.Emitted
	mctx.EffectScope, mctx.EffectOrdinal = "", 0
	if mctx.Env.EventID != "" || p.dedup != nil {
		mctx.EffectScope = h.scope
	}
	err := p.runHandlerEffect(ctx, mctx, h, emit)
	if h.blocked != nil {
		return
	}
	if err != nil {
		p.handlerFailed(ctx, mctx, *h.m, err)
		idempotency.Fail(ctx, err)
		mctx.Failure = err
		return
	}
	if engagedBy(mctx, h.m.Kind, before) {
		mctx.Engaged = true
	}
}

func (p *Pipeline) runHandlerEffect(ctx context.Context, c *module.Context, h *boundHandler, emit module.Emit) error {
	if h.m.ProtectReplay {
		return p.dedup.Effect(ctx, EffectRef{Identity: EventIdentity(&c.Env), Effect: c.EffectScope}, func(ctx context.Context) error {
			return p.invokeHandler(ctx, c, h, emit)
		})
	}
	return p.invokeHandler(ctx, c, h, emit)
}

func (p *Pipeline) invokeHandler(ctx context.Context, c *module.Context, h *boundHandler, emit module.Emit) error {
	// Return through Effect so unstarted handlers release their prepared leases.
	if h.blocked != nil {
		return h.blocked
	}
	c.EffectContext = ctx
	before := c.Emitted
	err := h.handle(ctx, c, emit)
	if err == nil && c.Emitted > before {
		p.recordModuleOutputs(ctx, c, moduleLabel(*h.m), before)
	}
	return err
}

func engagedBy(mctx *module.Context, kind module.Kind, emittedBefore int) bool {
	if !viewerEngagement(mctx.Env.Type) {
		return false
	}
	return mctx.Emitted > emittedBefore || kind == module.KindOptIn
}

func viewerEngagement(eventType string) bool {
	if eventType == eventsub.ChatMessage || strings.HasPrefix(eventType, "channel.ad_break.") {
		return false
	}
	return strings.HasPrefix(eventType, "channel.")
}

func (p *Pipeline) handlerFailed(ctx context.Context, mctx *module.Context, m module.Module, err error) {
	p.log.Error("module handler failed",
		zap.String("module", moduleLabel(m)),
		zap.String("type", mctx.Env.Type),
		module.BIDField(mctx.BroadcasterID),
		zap.Error(err))
	if txn := newrelic.FromContext(ctx); txn != nil {
		txn.AddAttribute("module.failed", moduleLabel(m))
		monitor.NoticeError(txn, err)
	}
}

func notice(ctx context.Context, err error) {
	if txn := newrelic.FromContext(ctx); txn != nil {
		monitor.NoticeError(txn, err)
	}
}
