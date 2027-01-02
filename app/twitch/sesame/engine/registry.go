// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"slices"
	"strconv"

	"ItsBagelBot/app/twitch/sesame/module"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/event/eventsub"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

type BoundCommand struct {
	Cmd   module.Command
	Owner module.Module
}

type Registry struct {
	variableModules map[string]module.Module
	variableFields  map[string]map[string]int
	byName          map[string]module.Module
	byEvent         map[string]*eventRoute
	commands        map[string][]BoundCommand
	needViews       map[string]bool
	baseChat        *chatPlan
	buildChat       func(map[string]projection.ModuleView) *chatPlan
}

func NewRegistry(log *zap.Logger, mods ...module.Module) *Registry {
	r := &Registry{
		variableModules: make(map[string]module.Module),
		variableFields:  make(map[string]map[string]int),
		byName:          make(map[string]module.Module),
		byEvent:         make(map[string]*eventRoute),
		commands:        make(map[string][]BoundCommand),
		needViews:       make(map[string]bool),
	}
	for _, m := range mods {
		if m.Name != "" {
			r.byName[m.Name] = m
		}
		if len(m.Variables) > 0 {
			r.variableModules[m.Name] = m
			r.variableFields[m.Name] = namespaceFieldIndex(m.Variables)
		}
		r.indexEvents(m)
		r.indexCommands(log, m)
	}
	r.buildChat = r.compileChat
	r.baseChat = r.compileChat(nil)
	return r
}

type eventRoute struct {
	handlers  []registeredHandler
	protected []int
	alpha     bool
}

type registeredHandler struct {
	m        *module.Module
	config   codec.RawMessage
	compiled bool
	handle   module.EventHandler
	scope    string
}

func (r *Registry) indexEvents(m module.Module) {
	for evt, handle := range m.Events {
		route := r.byEvent[evt]
		if route == nil {
			route = &eventRoute{}
			r.byEvent[evt] = route
		}
		route.add(m, handle)
		if m.Kind != module.KindCore {
			r.needViews[evt] = true
		}
	}
}

func (r *eventRoute) add(m module.Module, handle module.EventHandler) {
	scope := "handler:" + m.Name
	if m.Name == "" {
		scope = "handler:core:" + strconv.Itoa(len(r.handlers))
	}
	r.register(registeredHandler{m: &m, handle: handle, scope: scope})
}

func (r *eventRoute) register(h registeredHandler) {
	ordinal := len(r.handlers)
	r.handlers = append(r.handlers, h)
	r.alpha = r.alpha || h.m.Alpha
	if h.m.ProtectReplay && h.handle != nil {
		r.protected = append(r.protected, ordinal)
	}
}

func (r *Registry) indexCommands(log *zap.Logger, m module.Module) {
	for _, cmd := range m.Commands {
		r.bind(log, m, cmd, cmd.Name)
		for _, alias := range cmd.Aliases {
			r.bind(log, m, cmd, alias)
		}
		if m.Kind != module.KindCore {
			r.needViews[eventsub.ChatMessage] = true
		}
	}
}

func (r *Registry) bind(log *zap.Logger, m module.Module, cmd module.Command, trigger string) {
	if trigger == "" {
		return
	}
	owners := r.commands[trigger]
	if i := slices.IndexFunc(owners, alwaysClaims); i >= 0 && log != nil {
		log.Warn("engine: shadowed command trigger is unreachable",
			zap.String("trigger", trigger),
			zap.String("module", moduleLabel(m)),
			zap.String("kept_owner", moduleLabel(owners[i].Owner)),
		)
	}
	r.commands[trigger] = append(owners, BoundCommand{Cmd: cmd, Owner: m})
}

func alwaysClaims(bc BoundCommand) bool {
	return bc.Owner.Kind == module.KindCore && !bc.Owner.Trial && bc.Cmd.When == nil
}

func (r *Registry) For(eventType string) []module.Module {
	route := r.byEvent[eventType]
	if route == nil {
		return nil
	}
	mods := make([]module.Module, len(route.handlers))
	for i := range route.handlers {
		mods[i] = *route.handlers[i].m
	}
	return mods
}

func (r *Registry) NeedsModuleViews(eventType string) bool { return r.needViews[eventType] }

func (r *Registry) Command(name string) (BoundCommand, bool) {
	owners := r.commands[name]
	if len(owners) == 0 {
		return BoundCommand{}, false
	}
	return owners[0], true
}

func (r *Registry) ResolveCommand(name string) (bc BoundCommand, num string, ok bool) {
	owners, num := r.resolveOwners(name)
	if len(owners) == 0 {
		return BoundCommand{}, "", false
	}
	return owners[0], num, true
}

func (r *Registry) resolveOwners(name string) (owners []BoundCommand, num string) {
	if owners := r.commands[name]; len(owners) > 0 {
		return owners, ""
	}
	base, digits := splitTrailingDigits(name)
	if digits == "" || base == "" {
		return nil, ""
	}
	if owners := r.commands[base]; len(owners) > 0 && owners[0].Cmd.NumericSuffix {
		return owners, digits
	}
	return nil, ""
}

func (r *Registry) Commands() map[string][]BoundCommand { return r.commands }

func (r *Registry) AnalyticsNames() map[catalog.Kind][]string {
	modules := []string{"core"}
	for name := range r.byName {
		modules = append(modules, name)
	}
	var commands []string
	for _, owners := range r.commands {
		for _, bc := range owners {
			commands = append(commands, bc.Cmd.Name)
			modules = append(modules, bc.analyticsModule())
		}
	}
	return map[catalog.Kind][]string{catalog.KindModule: modules, catalog.KindCommand: commands}
}

func moduleLabel(m module.Module) string {
	if m.Name != "" {
		return m.Name
	}
	return "core"
}

func moduleBeta(reg *Registry, name string) bool {
	for _, m := range reg.For(eventsub.ChatMessage) {
		if m.Name == name {
			return m.Beta
		}
	}
	return false
}
