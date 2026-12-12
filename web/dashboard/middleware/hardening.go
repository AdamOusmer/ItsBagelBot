// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"cmp"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/overlays"
	"ItsBagelBot/web/dashboard/platform/harden"
	"ItsBagelBot/web/dashboard/services"
)

const (
	localEnv             = "local"
	defaultOverlayOrigin = "https://overlay.itsbagelbot.com"
	audioOrbStyleHash    = "'sha256-bcX2M6hOeEgeI9Ttj3KtXWZuoRsKenyQAlXswSnLakA='"
)

const permissionsPolicy = "camera=(), microphone=(), geolocation=(), payment=(), join-ad-interest-group=(), run-ad-auction=(), shared-storage=(), browsing-topics=()"

var scriptTag = regexp.MustCompile(`<script[\s>]`)

// A path added here posts without a CSRF token.
var CSRFExcept = []string{"webhooks/*", "oauth/desktop/token", "u/*", "lang", "cursor", "auth/logout"}

func requestOrigin(r *web.Request, configured string) string {
	if configured != "" {
		return configured
	}
	scheme := "http"
	if r.IsSecure() {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func RequestOrigin(r *web.Request) string {
	return requestOrigin(r, services.From(r.Context()).Config.Origin)
}

func SameOrigin(r *web.Request) bool {
	return r.Header.Get("Origin") == RequestOrigin(r)
}

func RequireSameOrigin() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		if !SameOrigin(r) {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	})
}

func isImmutableAsset(path string) bool {
	return strings.HasPrefix(path, "/build/assets/") || strings.HasPrefix(path, "/build/_app/immutable/")
}

func setContentSecurityPolicy(r *web.Request, res *web.Response) {
	cfg := services.From(r.Context()).Config
	if cfg.AppEnv == localEnv {
		return
	}
	overlay := cmp.Or(cfg.OverlayOrigin, defaultOverlayOrigin)
	harden.SetContentSecurityPolicy(res, harden.ContentSecurityPolicy(
		harden.ImageSources+" "+overlays.AssetOrigin,
		"media-src 'self' "+overlays.AssetOrigin,
		"style-src-elem 'self' "+audioOrbStyleHash,
		"frame-src "+overlay,
		"form-action 'self'",
	))
}

func annotateScripts(body []byte) []byte {
	matches := scriptTag.FindAllIndex(body, -1)
	if len(matches) == 0 {
		return body
	}
	const attr = ` data-cfasync="false"`
	out := make([]byte, 0, len(body)+len(matches)*len(attr))
	start := 0
	for _, match := range matches {
		delimiter := match[1] - 1
		out = append(out, body[start:delimiter]...)
		out = append(out, attr...)
		start = delimiter
	}
	return append(out, body[start:]...)
}

func Harden() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		res := next(r)
		// A shared-cached Set-Cookie would replay one visitor's cookie to everyone.
		if len(res.Cookies()) > 0 {
			withoutSharedCache(res)
		}
		if res.Status == http.StatusOK && isImmutableAsset(r.URL.Path) {
			res.Header.Set("Cache-Control", "public,max-age=31536000,immutable")
		}
		harden.Apply(res, permissionsPolicy)
		if harden.IsHTML(res) {
			if href := catalogPreloadHref(r, RequestLocale(r)); href != "" {
				res.Header.Add("Link", "<"+href+">; rel=\"preload\"; as=\"fetch\"; crossorigin=\"anonymous\"; nopush")
			}
			setContentSecurityPolicy(r, res)
			res.Body = annotateScripts(res.Body)
		}
		return res
	})
}
