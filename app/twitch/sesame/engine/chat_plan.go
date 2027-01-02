// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
)

type chatPlan struct {
	views       map[string]projection.ModuleView
	registry    *Registry
	route       *eventRoute
	timers      timerChatConfig
	automations bool
	disabled    func(module.ModuleName, module.TriggerName) bool
}

func (r *Registry) chatPlan(snapshot *projection.ModuleSnapshot) *chatPlan {
	plan := projection.DeriveModules(snapshot, r.buildChat)
	if plan.registry != r {
		return r.compileChat(snapshot.Views)
	}
	return plan
}

func (r *Registry) compileChat(views map[string]projection.ModuleView) *chatPlan {
	plan := &chatPlan{
		registry: r, views: views,
		timers:      projectedChatFlags(views),
		automations: views[catalog.ModAutomations].IsEnabled,
		disabled:    disabledLookup(views),
	}
	if route := r.byEvent[eventsub.ChatMessage]; route != nil {
		plan.route = route.compile(views)
	}
	return plan
}

func (r *eventRoute) compile(views map[string]projection.ModuleView) *eventRoute {
	out := &eventRoute{}
	for _, h := range r.handlers {
		config, enabled := moduleConfig(h.m, views)
		if !enabled || h.handle == nil {
			continue
		}
		h.config = config
		h.compiled = true
		out.register(h)
	}
	return out
}

func moduleConfig(m *module.Module, views map[string]projection.ModuleView) (codec.RawMessage, bool) {
	if m.Trial || m.Kind == module.KindCore {
		return nil, true
	}
	if m.Kind != module.KindDefault && m.Kind != module.KindOptIn {
		return nil, false
	}
	view, found := views[m.Name]
	if !found {
		return nil, m.Kind == module.KindDefault
	}
	return view.Configs, view.IsEnabled
}

func allowsModule(m *module.Module, c *module.Context) bool {
	if m.Trial {
		return c.Env.Trial()
	}
	if m.Beta && !c.Regress.IsPremium() {
		return false
	}
	if m.Alpha && !c.Alpha {
		return false
	}
	return m.Kind != module.KindOptIn || !c.Env.Trial()
}

func (h *registeredHandler) bind(c *module.Context, views map[string]projection.ModuleView) bool {
	if !h.compiled {
		return enableModule(h.m, views, c)
	}
	if !allowsModule(h.m, c) {
		return false
	}
	c.Config = h.config
	return true
}

func enableModule(m *module.Module, views map[string]projection.ModuleView, c *module.Context) bool {
	if !allowsModule(m, c) {
		return false
	}
	config, enabled := moduleConfig(m, views)
	if enabled {
		c.Config = config
	}
	return enabled
}

func (s *emitState) scanAutomations(views map[string]projection.ModuleView) bool {
	env := &s.mctx.Env
	switch env.Type {
	case eventsub.ChatMessage:
		return len(env.Senders) == 0 && s.intent.plan.automations
	case subMessageKind:
		return views[catalog.ModAutomations].IsEnabled
	default:
		return false
	}
}
