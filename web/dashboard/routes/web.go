// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package routes

import (
	"net/http"
	"strings"

	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/auth"
	"ItsBagelBot/web/dashboard/handlers/consent"
	"ItsBagelBot/web/dashboard/handlers/delegate"
	"ItsBagelBot/web/dashboard/handlers/system"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

func register(route *routing.Router, s *services.Services, features []Feature) {
	for _, feature := range features {
		feature(route, s)
	}
}

func Web(s *services.Services) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		registerAuth(route)
		shared := route.Without(lmiddleware.StartSession{}, lmiddleware.ValidateCSRFToken{}).
			Middleware(middleware.PublicShell()).
			WithHead(kit.PublicBase)
		shared.Get("/login", system.LoginPage)
		register(shared, s, EdgeFeatures)
		route.Get("/consent", consent.Show)
		route.Post("/consent", consent.Submit)
		sameOrigin := route.Middleware(middleware.RequireSameOrigin())
		sameOrigin.Post("/lang", system.Lang)
		sameOrigin.Post("/cursor", system.Cursor)
		route.Get("/error", system.ErrorPage)
		route.Get("/not-found", system.NotFound)
		register(route, s, PublicFeatures)
		route.Middleware(middleware.DelegateScope()).Group(func(scoped *routing.Router) {
			register(scoped, s, APIFeatures)
			scoped.Middleware(middleware.AppLayout()).Group(func(app *routing.Router) {
				register(app, s, AppFeatures)
			})
		})
		route.Fallback(func(r *web.Request) *web.Response {
			if strings.HasPrefix(r.URL.Path, "/build/") {
				return system.MissingBuildAsset(r)
			}
			return web.Abort(http.StatusNotFound)
		})
	}
}

func registerAuth(route *routing.Router) {
	route.Get(kit.TwitchLoginPath, auth.Login)
	route.Get("/auth/callback", auth.Callback)
	route.Get("/auth/impersonate", auth.Impersonate)
	route.Middleware(middleware.RequireSameOrigin()).Post("/auth/logout", auth.Logout)
	route.Get("/delegate/accept", delegate.Accept)
	route.Get("/delegate/enter", delegate.Enter)
	route.Get("/delegate/exit", delegate.Exit)
}

func Bare(s *services.Services) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, cfg *config.Config) {
		route.Get("/healthz", system.Healthz)
		route.Get("/readyz", system.Readyz)
		hosted := route.Middleware(TrustHosts(cfg))
		registerPublicFiles(hosted, cfg)
		hosted.Get("/service-worker.js", system.ServiceWorker)
		hosted.Get("/_app/version.json", system.VersionJSON)
		hosted.Get("/status", system.Status)
		register(hosted, s, BareFeatures)
	}
}
