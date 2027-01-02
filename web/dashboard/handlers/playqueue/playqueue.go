// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue

import (
	"net/http"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/playqueue"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/modules"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/actionerrors"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/lazyprop"
	"ItsBagelBot/web/dashboard/services"
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/playqueue", show)
	r.Post("/playqueue", action)
}

func RegisterAPI(r *routing.Router, _ *services.Services) {
	r.Get("/playqueue/live", live)
}

func signedIn(r *web.Request) (*session.Session, *web.Response) {
	cur := session.Current(r)
	if redirect := gate.GateModulePage(cur, catalog.ModQueue); redirect != nil {
		return nil, redirect
	}
	if cur == nil {
		return nil, web.Redirect("/login")
	}
	return cur, nil
}

func show(r *web.Request) *web.Response {
	cur, redirect := signedIn(r)
	if redirect != nil {
		return redirect
	}
	ctx, svc, uid := r.Context(), services.From(r.Context()), cur.EffectiveID()
	settings := sync.OnceValue(func() pageSettings { return readSettings(ctx, svc, uid) })
	line := sync.OnceValue(func() Line {
		return readLine(ctx, svc, uid, func() playqueue.Settings { return settings().rules })
	})
	reward := sync.OnceValue(func() *rewardView { return readReward(ctx, svc, uid, settings().rules.RewardID) })
	if r.Header.Get("X-Inertia-Partial-Data") == "" {
		var wg sync.WaitGroup
		wg.Go(func() { line() })
		wg.Go(func() { reward() })
		wg.Wait()
	}
	return inertia.Render("PlayQueue", inertia.Props{
		"enabled":  lazyprop.Pick(settings, func(s pageSettings) bool { return s.enabled }),
		"revision": lazyprop.Pick(settings, func(s pageSettings) int { return s.revision }),
		"config":   lazyprop.Pick(settings, func(s pageSettings) map[string]string { return s.config }),
		"blocked":  lazyprop.Pick(settings, pageSettings.blocked),
		"degraded": lazyprop.Pick(settings, func(s pageSettings) bool { return s.degraded }),
		"line":     lazyprop.Pick(line, func(l Line) Line { return l }),
		"reward":   lazyprop.Pick(reward, func(v *rewardView) *rewardView { return v }),
	})
}

func live(r *web.Request) *web.Response {
	cur, redirect := signedIn(r)
	if redirect != nil {
		return redirect
	}
	line := currentLine(r.Context(), services.From(r.Context()), cur.EffectiveID())
	return web.JSON(line).WithHeader("Cache-Control", "no-store")
}

func refuse(r *web.Request, status int, message string) *web.Response {
	text := actionerrors.Translate(services.From(r.Context()).Catalog, middleware.RequestLocale(r), message)
	return forms.Refusal(r, status, text)
}

func patch(r *web.Request) *web.Response {
	cur := session.Current(r)
	if redirect := gate.GateModulePage(cur, catalog.ModQueue); redirect != nil {
		return redirect
	}
	if cur == nil {
		return refuse(r, http.StatusUnauthorized, "Not signed in.")
	}
	form, err := forms.ReadForm(r)
	if err != nil {
		return web.Fail(err)
	}
	def, _ := catalog.Module(catalog.ModQueue)
	if status, text := gate.ModuleWriteDenial(r.Context(), services.From(r.Context()), cur, def); status != 0 {
		return refuse(r, status, text)
	}
	res, _ := modules.PatchSettings(r, def, form)
	return res
}

func action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	if name == "patch" {
		return patch(r)
	}
	if run, known := actions[name]; known {
		return run(r)
	}
	return forms.UnknownAction(name)
}
