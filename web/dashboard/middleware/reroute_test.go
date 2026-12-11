// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"

	appmiddleware "ItsBagelBot/web/dashboard/middleware"
)

func TestRerouteServesStatsAndQueueHosts(t *testing.T) {
	cases := []struct{ host, path, want string }{
		{"stats.itsbagelbot.com", "/", "/stats"},
		{"stats.itsbagelbot.com", "/other", "/other"},
		{"queue.itsbagelbot.com", "/bob", "/queue/bob"},
		{"queue.itsbagelbot.com", "/@bob/data", "/queue/@bob/data"},
		{"queue.itsbagelbot.com", "/login", "/login"},
		{"queue.itsbagelbot.com", "/robots.txt", "/robots.txt"},
		{"dashboard.itsbagelbot.com", "/bob", "/bob"},
	}
	for _, c := range cases {
		request := httptest.NewRequest(http.MethodGet, "https://"+c.host+c.path, nil)
		seen := ""
		appmiddleware.Reroute().Handle(web.NewRequest(request), func(r *web.Request) *web.Response {
			seen = r.URL.Path
			return web.Text("ok")
		})
		if seen != c.want {
			t.Errorf("%s%s routed to %q, want %q", c.host, c.path, seen, c.want)
		}
	}
}
