// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware

import (
	"context"
	"regexp"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
)

var queuePath = regexp.MustCompile(`^/(@?\w+)(/data)?/?$`)

var topLevelRoutes = map[string]bool{
	"auth": true, "cursor": true, "delegate": true, "events": true, "goodbye": true, "healthz": true, "lang": true,
	"login": true, "queue": true, "readyz": true, "spotify": true, "stats": true, "status": true, "user": true, "welcome": true,
}

func rerouted(host kit.SeoHost, path string) string {
	switch host {
	case kit.SeoStats:
		if path == "/" {
			return "/stats"
		}
	case kit.SeoQueue:
		match := queuePath.FindStringSubmatch(path)
		if match != nil && !topLevelRoutes[match[1]] {
			return "/queue/" + match[1] + match[2]
		}
	}
	return ""
}

type originalPathKey struct{}

func OriginalPath(r *web.Request) string {
	if path, ok := r.Context().Value(originalPathKey{}).(string); ok {
		return path
	}
	return r.URL.Path
}

func Reroute() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		target := rerouted(kit.SeoHostOf(r.Hostname()), r.URL.Path)
		if target == "" {
			return next(r)
		}
		original := r.URL.Path
		r.URL.Path, r.URL.RawPath = target, ""
		return next(r.WithContext(context.WithValue(r.Context(), originalPathKey{}, original)))
	})
}
