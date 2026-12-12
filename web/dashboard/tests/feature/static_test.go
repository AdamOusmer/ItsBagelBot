// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestEveryPublicFileIsServedBeforeTheUserRoute(t *testing.T) {
	entries, err := os.ReadDir("../../public")
	if err != nil {
		t.Fatal(err)
	}
	client := tests.New(t)
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			client.Get("/" + entry.Name()).AssertOK()
		}
	}
}

func TestSingleSegmentPathsStillReachTheLeaderboard(t *testing.T) {
	res := tests.New(t).Get("/someuser")
	if got := res.Header.Get("Content-Type"); !strings.Contains(got, "text/html") {
		t.Fatalf("/someuser answered %q with status %d", got, res.Status)
	}
}

func TestHTMLCarriesTheDashboardContentSecurityPolicy(t *testing.T) {
	got := tests.New(t).Get("/login").AssertOK().Header.Get("Content-Security-Policy")
	directives := strings.Split(got, "; ")
	for _, want := range []string{
		"default-src 'self'",
		"script-src 'self' https://js-agent.newrelic.com",
		"style-src 'self'",
		"style-src-elem 'self' 'sha256-bcX2M6hOeEgeI9Ttj3KtXWZuoRsKenyQAlXswSnLakA='",
		"img-src 'self' data: https://cdn.itsbagelbot.com",
		"media-src 'self' https://cdn.itsbagelbot.com",
		"frame-src https://overlay.itsbagelbot.com",
		"form-action 'self'",
		"frame-ancestors 'none'",
	} {
		if !slices.Contains(directives, want) {
			t.Fatalf("Content-Security-Policy %q lacks %q", got, want)
		}
	}
}

func TestStaticCacheHeadersMatchServeNode(t *testing.T) {
	client := tests.New(t)
	offline := client.Get("/offline.html").AssertOK()
	if got := offline.Header.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("/offline.html Cache-Control = %q, want no-cache", got)
	}
	favicon := client.Get("/favicon.ico").AssertOK()
	if got := favicon.Header.Get("Cache-Control"); got != "public, max-age=86400" {
		t.Fatalf("/favicon.ico Cache-Control = %q", got)
	}
	if got := favicon.Header.Get("CDN-Cache-Control"); got != "max-age=604800, stale-while-revalidate=86400, stale-if-error=86400" {
		t.Fatalf("/favicon.ico CDN-Cache-Control = %q", got)
	}
	ver := client.Get("/_app/version.json").AssertOK()
	if got := ver.Header.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("/_app/version.json Cache-Control = %q", got)
	}
	if got := ver.Header.Get("CDN-Cache-Control"); got != "max-age=30, stale-while-revalidate=30" {
		t.Fatalf("/_app/version.json CDN-Cache-Control = %q", got)
	}
}

func TestMissingBuildAssetsReturn404NoStore(t *testing.T) {
	cases := []struct {
		path, contentType string
	}{
		{"/build/assets/missing.js", "application/javascript"},
		{"/build/assets/missing.css", "text/css"},
		{"/build/assets/missing.bin", "text/plain; charset=utf-8"},
	}
	client := tests.New(t).WithoutRedirects()
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			res := client.Get(tc.path).AssertStatus(http.StatusNotFound)
			if got := res.Header.Get("Cache-Control"); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", got)
			}
			if got := res.Header.Get("Content-Type"); got != tc.contentType {
				t.Fatalf("Content-Type = %q, want %q", got, tc.contentType)
			}
		})
	}
}

func TestInertiaVersionMismatchReturns409(t *testing.T) {
	res := tests.New(t).
		WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", "stale-build-version").
		Get("/not-found").
		AssertStatus(http.StatusConflict)
	if res.Header.Get("X-Inertia-Location") == "" {
		t.Fatal("expected X-Inertia-Location on 409 version mismatch")
	}
}
