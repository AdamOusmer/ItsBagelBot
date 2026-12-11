// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

type (
	call    = commands.ModuleCall
	outcome = commands.ModuleOutcome
)

func environment(c call) (context.Context, *services.Services) {
	ctx := c.Request.Context()
	return ctx, services.From(ctx)
}

func done(detail string) outcome { return outcome{Detail: detail} }

func invalid() outcome { return outcome{Invalid: true} }

func refuse(status int, message string) outcome {
	return outcome{Refusal: &commands.ModuleRefusal{Status: status, Data: map[string]any{"ok": false, "error": message}}}
}

type moduleID string

const (
	countersModule moduleID = catalog.ModCounters
	timersModule   moduleID = catalog.ModTimers
	quotesModule   moduleID = catalog.ModQuotes
)

func (m moduleID) action(op string, opts commands.ModuleActionOpts, run commands.ModuleMutation) web.Handler {
	return commands.ModuleAction(string(m), op, run, opts)
}

func dispatch(r *web.Request, actions map[string]web.Handler) *web.Response {
	name := forms.ActionName(r)
	handle, ok := actions[name]
	if !ok {
		return forms.UnknownAction(name)
	}
	return handle(r)
}

type page struct {
	component string
	module    string
	read      func(ctx context.Context, uid string) (inertia.Props, error)
	blank     func() inertia.Props
}

func (p page) render(r *web.Request) *web.Response {
	current := session.Current(r)
	if deny := gate.GateModulePage(current, p.module); deny != nil {
		return deny
	}
	props, err := inertia.Props(nil), errors.New("signed out")
	if current != nil {
		props, err = p.read(r.Context(), current.EffectiveID())
	}
	if err != nil {
		props = p.blank()
		props["degraded"] = true
	}
	return inertia.Render(p.component, props)
}

func lowerLogin(raw string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "@"))
}
