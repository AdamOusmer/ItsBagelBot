// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bootstrap

import (
	"context"
	"net/http"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	valkey_go "github.com/valkey-io/valkey-go"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/errorpage"
	"ItsBagelBot/web/console/platform/servetls"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/console/platform/spans"
	"ItsBagelBot/web/console/platform/store"

	appmiddleware "ItsBagelBot/web/admin/middleware"
	"ItsBagelBot/web/admin/resources"
	"ItsBagelBot/web/admin/routes"
	"ItsBagelBot/web/admin/services"
)

// The dashboard keys its sessions under "laravel:"; sharing that prefix would let one app read the other's sessions.
const storePrefix = "laravel:admin:"

func valkeyOf(ctx context.Context) valkey_go.Client { return services.From(ctx).Valkey }

func Options() laravel.Options { return spans.Protect(OptionsWith(services.New)) }

func OptionsWith(build func(*config.Env, *laravel.App) *services.Services) laravel.Options {
	svc := &services.Services{}
	backend := store.Backend{Prefix: storePrefix, Client: valkeyOf}
	var appRef *laravel.App

	return laravel.Options{
		Routes: laravel.Routes{
			Web:  routes.Web(svc),
			Bare: routes.Bare(svc),
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Proxies = []string{"*"}
			m.Global.Prepend(appmiddleware.Harden())
			m.Remove(middleware.TrustHosts{}, middleware.TrimStrings{}, middleware.ConvertEmptyStrings{})
			m.Replace(middleware.EncryptCookies{Except: []string{kit.LocaleCookie}})
			m.Replace(middleware.ValidateCSRFToken{Except: appmiddleware.CSRFExcept})
			m.Web.Prepend(middleware.TrustHosts{}, session.CaptureLegacyCookie(), store.RememberSessionReads())
			m.Web.Append(
				session.ConvertLegacySession(session.AdminAAD, func(r *web.Request) string {
					return services.From(r.Context()).Config.SessionKey
				}),
				spans.Middleware(),
				appmiddleware.Locale(),
				appmiddleware.StaffGate(),
				inertia.Middleware{Share: appmiddleware.RootProps, ErrorPage: "Error"},
				appmiddleware.RootLang(),
			)
		},
		Errors:    web.Errors{Respond: errorpage.Respond},
		Views:     resources.Views,
		ViewFuncs: kit.ViewFuncs,
		Commands:  []laravel.Command{&servetls.Command{Handler: func() http.Handler { return appRef }}},

		Register: func(app *laravel.Registrar) error {
			lifetime := time.Duration(app.Env().Int("SESSION_LIFETIME", int(session.TTL/time.Minute))) * time.Minute
			app.SessionStore(store.Driver, store.NewSessionStore(lifetime, backend))
			app.CacheStore(store.Driver, store.NewCacheStore(backend))
			return nil
		},

		Ticks: ticks(),

		Services: func(env *config.Env, app *laravel.App) any {
			appRef = app
			*svc = *build(env, app)
			return svc
		},
	}
}
