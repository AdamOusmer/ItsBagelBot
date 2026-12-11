// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"
	lsession "go.laravel.com/session"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/session"
)

const DeployCacheTag = "dashboard-edge-shell"

const staleIfErrorSec = 86400

var sharedLocales = []kit.Locale{"en", "fr"}

type EdgePolicy struct {
	FreshSec, StaleSec int
	Tags               []string
	Capped             bool
	CacheNotFound      bool
}

func readOnly(r *web.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}

func customizedRender(r *web.Request) bool {
	return r.CookieValue(kit.LocaleCookie) != "" || r.URL.Query().Has("lang") || r.CookieValue(session.CursorCookie) == "0"
}

func anonymousDefaultRender(r *web.Request) bool {
	if session.Current(r) != nil || !slices.Contains(sharedLocales, RequestLocale(r)) {
		return false
	}
	return !customizedRender(r)
}

func (p EdgePolicy) statusCacheable(res *web.Response) bool {
	return res.Status == http.StatusOK || (p.CacheNotFound && res.Status == http.StatusNotFound)
}

func shapedInertiaRead(r *web.Request) bool {
	for name := range r.Header {
		if strings.HasPrefix(name, "X-Inertia-") && name != "X-Inertia-Version" {
			return true
		}
	}
	return false
}

func sharedFragile(r *web.Request, res *web.Response) bool {
	inertiaRead := r.Header.Get("X-Inertia") != ""
	return inertiaRead != dataURL(r) || shapedInertiaRead(r) || len(res.Cookies()) > 0
}

func (p EdgePolicy) cacheable(r *web.Request, res *web.Response) bool {
	if !readOnly(r) || sharedFragile(r, res) {
		return false
	}
	return p.statusCacheable(res) && anonymousDefaultRender(r)
}

func (p EdgePolicy) staleIfError() int {
	if p.Capped {
		return 0
	}
	return staleIfErrorSec
}

func EdgeShared(r *web.Request, res *web.Response, policy EdgePolicy) *web.Response {
	if !policy.cacheable(r, res) {
		return res
	}
	tags := append([]string{DeployCacheTag}, policy.Tags...)
	res.WithHeader("Cache-Control", "public, max-age=0")
	res.WithHeader("CDN-Cache-Control", fmt.Sprintf("max-age=%d, stale-while-revalidate=%d, stale-if-error=%d", policy.FreshSec, policy.StaleSec, policy.staleIfError()))
	res.WithHeader("Cache-Tag", strings.Join(tags, ","))
	res.Header.Add("Vary", "Accept-Language")
	return res
}

func withoutSharedCache(res *web.Response) {
	if res.Header.Get("CDN-Cache-Control") == "" {
		return
	}
	res.Header.Del("CDN-Cache-Control")
	res.Header.Del("Cache-Tag")
	res.Header.Set("Cache-Control", "no-store")
}

const (
	inertiaDataParam = "inertia"
	inertiaDataMark  = inertiaDataParam + "="
)

type dataURLKey struct{}

func dataURL(r *web.Request) bool {
	marked, _ := r.Context().Value(dataURLKey{}).(bool)
	return marked
}

func withoutDataParam(query string) (kept []string, marks int) {
	for _, part := range strings.Split(query, "&") {
		if part == inertiaDataParam || strings.HasPrefix(part, inertiaDataMark) {
			marks++
			continue
		}
		kept = append(kept, part)
	}
	return kept, marks
}

func canonicalDataURL(query string, marks int) bool {
	return marks == 1 && (query == inertiaDataMark || strings.HasSuffix(query, "&"+inertiaDataMark))
}

func InertiaDataURL() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		kept, marks := withoutDataParam(r.URL.RawQuery)
		if marks == 0 {
			return next(r)
		}
		canonical := canonicalDataURL(r.URL.RawQuery, marks)
		r.URL.RawQuery = strings.Join(kept, "&")
		r.RequestURI = r.URL.RequestURI()
		res := next(r.WithContext(context.WithValue(r.Context(), dataURLKey{}, canonical)))
		if !canonical {
			withoutSharedCache(res)
		}
		return res
	})
}

type optionalSession struct {
	start lmiddleware.StartSession
}

func (m optionalSession) Handle(r *web.Request, next web.Next) *web.Response {
	if r.HasSession() {
		return next(r)
	}
	if _, err := r.Cookie(config.From(r).Session.Cookie); err != nil && !session.HasLegacyCookie(r) {
		return next(r)
	}
	return m.start.Handle(r, next)
}

func OptionalSession(store lsession.Store) web.Middleware {
	return optionalSession{start: lmiddleware.StartSession{Store: store}}
}
