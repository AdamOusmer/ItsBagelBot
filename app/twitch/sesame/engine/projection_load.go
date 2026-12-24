// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
package engine

import (
	"context"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/projection"
)

func traceEnvelope(ctx context.Context, env *lane.Envelope) {
	if txn := traceFrom(ctx); txn != nil {
		txn.AddAttribute("event.type", env.Type)
		txn.AddAttribute("event.lane", string(env.Lane))
		txn.AddAttribute("event.origin", env.Origin)
	}
}
func (p *Pipeline) ensureLocale(ctx context.Context, c *module.Context) { c.EnsureLocale(ctx) }
func (p *Pipeline) readLocale(ctx context.Context, id uint64) (string, error) {
	u, err := p.proj.User(ctx, id)
	return u.Locale, err
}

// Keep older Reader implementations and fakes compatible.
type channelLoader interface {
	LoadChannel(context.Context, uint64, bool) (map[string]projection.ModuleView, projection.User, error)
}

type snapshotLoader interface {
	LoadChannelSnapshot(context.Context, uint64, bool, bool) (*projection.ModuleSnapshot, projection.User, error)
}

func (p *Pipeline) loadMessageProjections(ctx context.Context, c *module.Context, intent *commandIntent) (map[string]projection.ModuleView, error) {
	segment := startStage(ctx, stageDependencyProjection)
	needLocale := p.needsMessageLocale(c, intent)
	views, err := p.loadChannel(ctx, c, intent, needLocale)
	endStageForError(segment, err, "error")
	if err != nil {
		return nil, err
	}
	if c.Env.Type == eventsub.ChatMessage && intent.plan == nil {
		intent.plan = p.registry.baseChat
		if views != nil {
			intent.plan = p.registry.compileChat(views)
		}
	}
	return views, nil
}

func (p *Pipeline) loadChannel(ctx context.Context, c *module.Context, intent *commandIntent, locale bool) (map[string]projection.ModuleView, error) {
	needModules := p.registry.NeedsModuleViews(c.Env.Type)
	if loader, ok := p.proj.(snapshotLoader); ok {
		snapshot, user, err := loader.LoadChannelSnapshot(ctx, c.BroadcasterID, needModules, locale)
		if locale {
			c.Locale, c.LocaleLoaded = user.Locale, true
		}
		if snapshot == nil {
			return nil, err
		}
		if c.Env.Type == eventsub.ChatMessage {
			intent.plan = p.registry.chatPlan(snapshot)
		}
		return snapshot.Views, err
	}
	if loader, ok := p.proj.(channelLoader); ok && locale {
		views, user, err := loader.LoadChannel(ctx, c.BroadcasterID, needModules)
		c.Locale, c.LocaleLoaded = user.Locale, true
		return views, err
	}
	return p.moduleViews(ctx, c.Env.Type, c.BroadcasterID)
}

func (p *Pipeline) needsMessageLocale(c *module.Context, intent *commandIntent) bool {
	if c.Env.Trial() {
		return false
	}
	if c.Env.Type != eventsub.ChatMessage {
		return p.registry.byEvent[c.Env.Type] != nil
	}
	if len(intent.owners) == 0 {
		return false
	}
	bc := &intent.owners[0]
	if bc.Owner.Trial {
		return false
	}
	if bc.Owner.Beta && !c.Regress.IsPremium() {
		return false
	}
	return permits(c, bc.Cmd.AllowedUserID, bc.Cmd.Perm)
}

// Resolve at emit time, after a baked command or a lazy chat handler has loaded
// locale. Capturing the empty Context locale before stages loses that value.
func (s *emitState) outputLocale(ctx context.Context) string {
	if s.mctx == nil {
		return s.locale
	}
	s.mctx.EnsureLocale(ctx)
	return s.mctx.Locale
}

// Activity observers localize handled-command events even when dispatch was
// gated or found no active command. Ordinary silent chat has no such output.
func (p *Pipeline) observerLocale(ctx context.Context, c *module.Context) string {
	if c.Command != "" && len(p.observers) > 0 {
		c.EnsureLocale(ctx)
	}
	return c.Locale
}

func (p *Pipeline) ensureHandlerLocale(ctx context.Context, c *module.Context) {
	if c.Env.Type != eventsub.ChatMessage {
		c.EnsureLocale(ctx)
	}
}
