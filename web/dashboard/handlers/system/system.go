// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package system

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/vite"
	"go.laravel.com/web"

	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	serviceName        = "console-dashboard"
	serviceWorkerEntry = "resources/js/service-worker.ts"
)

var shownErrorCodes = []int{401, 403, 500, 502, 503}

func noStore(res *web.Response) *web.Response { return res.WithHeader("Cache-Control", "no-store") }

func Healthz(*web.Request) *web.Response {
	return noStore(web.Text("ok"))
}

// Readyz gates only on NATS: a Valkey outage must not pull every replica out of rotation.
func Readyz(r *web.Request) *web.Response {
	if !services.From(r.Context()).RPC.Ready() {
		return noStore(web.Text("not ready").WithStatus(http.StatusServiceUnavailable))
	}
	return noStore(web.Text("ok"))
}

type check struct {
	Name      string `json:"name"`
	OK        bool   `json:"ok"`
	Optional  bool   `json:"optional,omitempty"`
	LatencyMS int64  `json:"latency_ms"`
}

type probe struct {
	name string
	run  func() bool
}

func (p probe) check() check {
	started := time.Now()
	return check{Name: p.name, OK: p.run(), LatencyMS: time.Since(started).Milliseconds()}
}

func rollup(checks []check) (string, int) {
	status, code := "ok", http.StatusOK
	for _, c := range checks {
		if c.OK {
			continue
		}
		if !c.Optional {
			return "down", http.StatusServiceUnavailable
		}
		status, code = "degraded", http.StatusMultiStatus
	}
	return status, code
}

func Status(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	ctx := r.Context()
	probes := []probe{
		{"nats", svc.RPC.Ready},
		{"valkey", func() bool { return svc.Revocations.Healthy() && pkgvalkey.Ping(ctx, svc.Valkey) == nil }},
		{"rate_limiter", func() bool { return limiterStoreWorks(ctx) }},
	}
	checks := make([]check, len(probes))
	var wg sync.WaitGroup
	for i, p := range probes {
		wg.Go(func() { checks[i] = p.check() })
	}
	wg.Wait()
	status, code := rollup(checks)
	return noStore(web.JSON(map[string]any{"service": serviceName, "status": status, "checks": checks}).WithStatus(code))
}

func errorCode(raw int) int {
	if slices.Contains(shownErrorCodes, raw) {
		return raw
	}
	return http.StatusInternalServerError
}

func ErrorPage(r *web.Request) *web.Response {
	code, _ := strconv.Atoi(r.URL.Query().Get("code"))
	status := errorCode(code)
	return inertia.Render("Error", inertia.Props{
		"error": map[string]any{"status": status, "message": "Internal Error"},
	}).WithStatus(status)
}

func VersionJSON(r *web.Request) *web.Response {
	hash, _ := vite.From(r).ManifestHash()
	return web.JSON(map[string]string{"version": hash}).
		WithHeader("Cache-Control", "no-cache").
		WithHeader("CDN-Cache-Control", "max-age=30, stale-while-revalidate=30")
}

func MissingBuildAsset(r *web.Request) *web.Response {
	contentType := "text/plain; charset=utf-8"
	switch {
	case strings.HasSuffix(r.URL.Path, ".css"):
		contentType = "text/css"
	case strings.HasSuffix(r.URL.Path, ".js"):
		contentType = "application/javascript"
	}
	return noStore(web.Text("Not found").WithStatus(http.StatusNotFound)).WithHeader("Content-Type", contentType)
}

func ServiceWorker(r *web.Request) *web.Response {
	url, err := vite.From(r.Context()).Asset(serviceWorkerEntry)
	if err != nil || strings.HasPrefix(url, "http") {
		return web.Abort(http.StatusNotFound)
	}
	return web.File(config.From(r).App.PublicPath(url)).
		WithHeader("Content-Type", "text/javascript; charset=utf-8").
		WithHeader("Service-Worker-Allowed", "/").
		WithHeader("Cache-Control", "no-cache")
}

func NotFound(*web.Request) *web.Response {
	return inertia.Render("Error", inertia.Props{
		"error": map[string]any{"status": http.StatusNotFound, "message": http.StatusText(http.StatusNotFound)},
	}).WithStatus(http.StatusNotFound)
}

func nextOr(next string) string {
	if safe := kit.SafeReturnPath(next); safe != "" {
		return safe
	}
	return "/"
}

func chosenLocale(r *web.Request, svc *services.Services, to string) (string, error) {
	current := session.Current(r)
	if current == nil {
		return to, nil
	}
	if err := svc.SetLocale(r.Context(), current.UserID, to); err != nil {
		return "", err
	}
	if current.Impersonating() {
		return string(kit.DefaultLocale), nil
	}
	return to, nil
}

func Lang(r *web.Request) *web.Response {
	form, err := r.Bind[struct {
		To   string `json:"to"`
		Next string `json:"next"`
	}]()
	if err != nil {
		return web.Redirect("/").WithStatus(http.StatusSeeOther)
	}
	res := web.Redirect(nextOr(form.Next)).WithStatus(http.StatusSeeOther)
	if !kit.IsLocale(form.To) {
		return res
	}
	chosen, err := chosenLocale(r, services.From(r.Context()), form.To)
	if err != nil {
		return web.Fail(err)
	}
	return res.WithCookie(cookie.New(kit.LocaleCookie, chosen, cookies.Year))
}

func Cursor(r *web.Request) *web.Response {
	body, _ := r.Bind[struct {
		Enabled bool `json:"enabled"`
	}]()
	value := "0"
	if body.Enabled {
		value = "1"
	}
	chosen := cookie.New(session.CursorCookie, value, cookies.Year)
	if current := session.Current(r); session.IsSelfSignIn(current) {
		if err := services.From(r.Context()).SetCursor(r.Context(), current.UserID, body.Enabled); err != nil {
			return web.JSON(map[string]bool{"ok": false}).WithStatus(http.StatusBadGateway).WithCookie(chosen)
		}
	}
	return web.JSON(map[string]bool{"ok": true}).WithCookie(chosen)
}

func LoginPage(r *web.Request) *web.Response {
	if session.Current(r) != nil && !r.URL.Query().Has("e") {
		return web.Redirect("/")
	}
	if r.Header.Get("X-Inertia") != "" {
		return inertia.Location(r.URL.RequestURI())
	}
	head.Merge(r, loginHead(r))
	page := web.View("public.login", newLoginView(r))
	if r.URL.Query().Has("e") || r.URL.Query().Has("next") {
		return page
	}
	return middleware.EdgeShared(r, page, middleware.EdgePolicy{FreshSec: 600, StaleSec: 86400})
}

func limiterStoreWorks(ctx context.Context) bool {
	_, err := cache.IncrementOrAdd(ctx, "status:probe", 1, 10*time.Second)
	return err == nil
}
