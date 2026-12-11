// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

type actor struct {
	r      *web.Request
	svc    *services.Services
	cur    *session.Session
	uid    string
	locale kit.Locale
}

func newActor(r *web.Request) (actor, bool) {
	cur := session.Current(r)
	if cur == nil {
		return actor{}, false
	}
	return actor{r: r, svc: services.From(r.Context()), cur: cur, uid: cur.EffectiveID(), locale: middleware.RequestLocale(r)}, true
}

func (a actor) ctx() context.Context { return a.r.Context() }

func (a actor) tr(message string) string {
	return actionerrors.Translate(a.svc.Catalog, a.locale, message)
}

func (a actor) premium() bool { return gate.BroadcasterPremium(a.ctx(), a.svc, a.cur) }

func automationsDef() catalog.ModuleDef {
	def, _ := catalog.Module(catalog.ModAutomations)
	return def
}

func (a actor) writeDenial() (status int, message string) {
	status, message = gate.ModuleWriteDenial(a.ctx(), a.svc, a.cur, automationsDef())
	if status == 0 {
		return 0, ""
	}
	return status, a.tr(message)
}

func (a actor) deniedFail() *web.Response {
	status, message := a.writeDenial()
	if status == 0 {
		return nil
	}
	return forms.Fail(a.r, status, map[string]any{"ok": false, "error": message})
}

func loginRedirect() *web.Response { return web.Redirect("/login") }

func moduleLoad(r *web.Request, component string, read func(a actor) (inertia.Props, error), blank func() inertia.Props) *web.Response {
	cur := session.Current(r)
	if denied := gate.GateModulePage(cur, catalog.ModAutomations); denied != nil {
		return denied
	}
	a, ok := newActor(r)
	if !ok {
		return loginRedirect()
	}
	props, err := read(a)
	if err != nil {
		props = blank()
		props["degraded"] = true
	}
	return inertia.Render(component, props)
}
