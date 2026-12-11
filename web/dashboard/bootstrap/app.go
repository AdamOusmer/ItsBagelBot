// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bootstrap

import (
	"context"
	"net/http"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	uitemplates "ItsBagelBot/ui/templates"
	"ItsBagelBot/web/dashboard/kit"
	appmiddleware "ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/servetls"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/platform/spans"
	"ItsBagelBot/web/dashboard/platform/store"
	"ItsBagelBot/web/dashboard/resources"
	"ItsBagelBot/web/dashboard/routes"
	"ItsBagelBot/web/dashboard/services"
)

func Options() laravel.Options {
	opts := OptionsWith(buildServices)
	applyRuntime(&opts)
	return opts
}

func dashboardValkey(ctx context.Context) valkey_go.Client { return services.From(ctx).Valkey }

func withOptionalSession(stack web.Stack) web.Stack {
	out := web.Stack{}
	for _, handler := range stack {
		out = append(out, handler)
		if start, ok := handler.(middleware.StartSession); ok {
			out = append(out, appmiddleware.OptionalSession(start.Store))
		}
	}
	return out
}

func OptionsWith(build func(*config.Env, *laravel.App) *services.Services) laravel.Options {
	svc := &services.Services{}
	var appRef *laravel.App

	return laravel.Options{
		Routes: laravel.Routes{
			Web:  routes.Web(svc),
			Bare: routes.Bare(svc),
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Prepend(appmiddleware.InertiaDataURL(), appmiddleware.Reroute(), appmiddleware.Harden())
			m.Remove(middleware.TrustHosts{}, middleware.TrimStrings{}, middleware.ConvertEmptyStrings{})
			m.Replace(middleware.EncryptCookies{Except: []string{"locale", "bagel_cursor"}})
			m.Replace(middleware.ValidateCSRFToken{Except: appmiddleware.CSRFExcept})
			m.Web = withOptionalSession(m.Web)
			m.Web.Prepend(routes.TrustHosts(cfg), session.CaptureLegacyCookie(), store.RememberSessionReads())
			m.Web.Append(
				session.ConvertLegacySession(session.DashboardAAD, func(r *web.Request) string {
					return services.From(r.Context()).Config.SessionKey
				}),
				appmiddleware.ErrorPages(),
				spans.Middleware(),
				appmiddleware.Prepare(),
				inertia.Middleware{Share: appmiddleware.RootProps, ErrorPage: "Error"},
				appmiddleware.RateLimit(),
				appmiddleware.Guard(),
				appmiddleware.RootLang(),
			)
		},
		Errors:    web.Errors{Respond: appmiddleware.RespondToError},
		Views:     resources.Views,
		ViewFuncs: kit.ViewFuncs,
		Commands:  []laravel.Command{&servetls.Command{Handler: func() http.Handler { return appRef }}},

		Register: func(app *laravel.Registrar) error {
			lifetime := time.Duration(app.Env().Int("SESSION_LIFETIME", int(session.TTL/time.Minute))) * time.Minute
			backend := store.Backend{Prefix: "laravel:", Client: dashboardValkey}
			app.SessionStore(store.Driver, store.NewSessionStore(lifetime, backend))
			app.CacheStore(store.Driver, store.NewCacheStore(backend))
			app.Views("ui", uitemplates.FS)
			return nil
		},

		Ticks: []laravel.Tick{deployPurgeTick(svc), analyticsFlushTick(svc)},

		Services: func(env *config.Env, app *laravel.App) any {
			appRef = app
			*svc = *build(env, app)
			return svc
		},
	}
}
