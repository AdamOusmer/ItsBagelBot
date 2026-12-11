// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package harden

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/web"
)

// Keep in sync with BASE_DIRECTIVES in web/kit/svelte-config.js.
var baseDirectives = []string{
	"default-src 'self'",
	"script-src 'self' https://js-agent.newrelic.com",
	"style-src 'self'",
	"style-src-attr 'unsafe-inline'",
	"font-src 'self'",
	"img-src 'self' data:",
	"connect-src 'self' https://dashboard.itsbagelbot.com https://*.nr-data.net",
	"object-src 'none'",
	"base-uri 'self'",
	"frame-ancestors 'none'",
}

func ContentSecurityPolicy(extra ...string) string {
	return strings.Join(append(slices.Clone(baseDirectives), extra...), "; ")
}

func SetContentSecurityPolicy(res *web.Response, policy string) {
	if IsHTML(res) {
		res.Header.Set("Content-Security-Policy", policy)
	}
}

func Apply(res *web.Response, permissionsPolicy string) {
	res.Header.Set("X-Content-Type-Options", "nosniff")
	res.Header.Set("X-Frame-Options", "DENY")
	res.Header.Set("Referrer-Policy", "same-origin")
	res.Header.Set("Permissions-Policy", permissionsPolicy)
	res.Header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	if noShare(res) {
		res.Header.Set("Cache-Control", "no-store")
	}
}

func noShare(res *web.Response) bool {
	if res.Header.Get("CDN-Cache-Control") != "" || res.Header.Get("Cache-Control") == "no-cache" {
		return false
	}
	return IsHTML(res) || (res.Status >= http.StatusMultipleChoices && res.Status < http.StatusBadRequest)
}

func IsHTML(res *web.Response) bool {
	return strings.Contains(res.Header.Get("Content-Type"), "text/html")
}
