// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"strings"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/lane"
	autocore "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/tmpl"
)

func (x *actionExec) variableScope() autocore.VariableScope {
	viewerID := x.run.Viewer.ID
	return autocore.VariableScope{
		Store:    x.ports.variables,
		Channel:  autocore.VariableOwner{BroadcasterID: x.run.BroadcasterID, Scope: automation.VariableScopeChannel},
		Viewer:   autocore.VariableOwner{BroadcasterID: x.run.BroadcasterID, ViewerID: viewerID, Scope: automation.VariableScopeViewer},
		OnViewer: viewerID != 0,
	}
}

func (x *actionExec) automationScope() autocore.AutomationScope {
	return autocore.AutomationScope{
		Event: x.run.Event, ArgMap: x.run.ArgMap, Locals: x.run.Locals, Args: x.run.Args,
		Locale: x.context().Locale, Points: x.run.points,
		CooldownEndMS: x.run.CooldownEndMS, CountdownEndMS: x.run.CountdownEndMS, Now: x.ports.clock,
	}
}

func (p *Pipeline) automationContext(ctx context.Context, run *AutomationRun) *module.Context {
	c := GetContext()
	c.Regress = run.Regress
	c.BroadcasterID = run.BroadcasterID
	c.Log = p.log
	c.Locale = run.Locale
	c.LocaleLookup = p.localeLookup
	if run.Env != nil {
		c.Env = *run.Env
	}
	if c.Env.BroadcasterUserID == "" {
		c.Env.BroadcasterUserID = run.Channel
	}
	applyViewer(&c.Env, run.Viewer)
	c.EnsureLocale(ctx)
	return c
}

func applyViewer(env *lane.Envelope, v Viewer) {
	if v.ID != 0 {
		env.ChatterUserID = strconv.FormatUint(v.ID, 10)
	}
	if v.Login != "" {
		env.ChatterUserLogin = v.Login
	}
	if v.Name != "" {
		env.ChatterUserName = v.Name
	}
}

func (x *actionExec) context() *module.Context {
	if x.tctx == nil {
		x.tctx = x.ports.scope.automationContext(x.ctx, x.run)
	}
	return x.tctx
}

type runVars struct {
	ready bool
	auto  autocore.AutomationScope
	pure  autocore.Pure
	msg   autocore.Message
}

func (v *runVars) Get(tok autocore.Var) (string, bool) {
	switch {
	case v.auto.Owns(tok):
		return v.auto.Get(tok)
	case v.pure.Owns(tok):
		return v.pure.Get(tok)
	case v.msg.Owns(tok):
		return v.msg.Get(tok)
	}
	return "", false
}

func (x *actionExec) lex(text string) []tmpl.Token {
	if toks, ok := x.run.Plan.Templates[text]; ok {
		return toks
	}
	return tmpl.Lex(text)
}

func (x *actionExec) resident(toks []tmpl.Token) bool {
	for _, tok := range toks {
		if tok.Kind == tmpl.KindVar && !x.residentVar(tok) {
			return false
		}
	}
	return true
}

func (x *actionExec) residentVar(tok tmpl.Token) bool {
	if _, conditional := tok.Cond(); conditional {
		return false
	}
	if (autocore.AutomationScope{Points: x.run.points}).Owns(tok) {
		return true
	}
	if _, namespaced := x.ports.scope.namespaceModule(tok); namespaced {
		return false
	}
	return (autocore.Pure{}).Owns(tok) || (autocore.Message{}).Owns(tok)
}

func (x *actionExec) renderResident(toks []tmpl.Token) string {
	if !x.vars.ready {
		x.vars = x.newRunVars()
	}
	x.vars.auto.Locals = x.run.Locals
	x.vars.auto.Points = x.run.points
	x.vars.auto.CooldownEndMS = x.run.CooldownEndMS
	x.vars.auto.CountdownEndMS = x.run.CountdownEndMS
	x.buf = autocore.Chain(nil).Render(x.buf[:0], toks, &x.vars)
	return string(x.buf)
}

func (x *actionExec) newRunVars() runVars {
	c := x.context()
	run := commandRun{c: c, command: x.run.Plan.Automation.ID, args: x.run.Args}
	return runVars{
		ready: true,
		auto:  x.automationScope(),
		pure:  x.pureScope(),
		msg:   messageVars(run),
	}
}

func (x *actionExec) pureScope() autocore.Pure {
	pure := autocore.Pure{Locale: x.context().Locale, Now: x.ports.clock}
	if x.repeatable() {
		pure.IntN = x.roll
	}
	return pure
}

func (x *actionExec) expand(text string) string { return x.expandWith(textRender{}, text) }

func (x *actionExec) expandForOutgress(text string) string {
	return x.expandWith(textRender{literalBraces: true}, text)
}

func (x *actionExec) scoped(r textRender) textRender {
	run := commandRun{c: x.context(), command: x.run.Plan.Automation.ID, args: x.run.Args}
	r.lex = x.lex
	r.chainOf = func(toks []tmpl.Token) autocore.Chain {
		return append(autocore.Chain{x.automationScope(), x.variableScope(), x.pureScope()}, x.ports.scope.commandChain(x.ctx, run, toks)...)
	}
	r.onErr = logScopeFailure(x.ports.log, run.c)
	return r
}

func (x *actionExec) expandWith(r textRender, text string) string {
	if strings.IndexByte(text, '{') < 0 {
		return text
	}
	r = x.scoped(r)
	flat, toks := r.tokens(x.ctx, text)
	switch {
	case !hasVarToken(toks):
		return flat
	case !r.literalBraces && x.resident(toks):
		return x.renderResident(toks)
	}
	return r.render(x.ctx, toks)
}
