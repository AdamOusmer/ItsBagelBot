// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/dashboard/tests"
)

func TestLoginPageIsSharedWithoutASessionCookie(t *testing.T) {
	res := tests.New(t).Get("/login").AssertOK()
	if got := res.Header.Get("CDN-Cache-Control"); got != "max-age=600, stale-while-revalidate=86400, stale-if-error=86400" {
		t.Fatalf("CDN-Cache-Control = %q", got)
	}
	if got := res.Header.Get("Cache-Tag"); got != "dashboard-edge-shell" {
		t.Fatalf("Cache-Tag = %q", got)
	}
	if got := res.Header.Get("Set-Cookie"); got != "" {
		t.Fatalf("a shared page must not set a cookie, got %q", got)
	}
}

func TestLoginPageWithAChosenLocaleStaysPrivate(t *testing.T) {
	res := tests.New(t).WithCookie("locale", "de").Get("/login").AssertOK()
	if got := res.Header.Get("CDN-Cache-Control"); got != "" {
		t.Fatalf("CDN-Cache-Control = %q", got)
	}
	if got := res.Header.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestInertiaReadsShareOnlyOnTheirOwnURL(t *testing.T) {
	const shared = "max-age=600, stale-while-revalidate=86400, stale-if-error=86400"
	cases := []struct {
		name    string
		path    string
		headers map[string]string
		want    string
	}{
		{"page url html", "/login", nil, shared},
		{"data url html", "/login?inertia=", nil, ""},
		{"marker twice html", "/login?inertia=&inertia=", nil, ""},
	}
	version := inertiaVersion(tests.New(t))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := tests.New(t).WithHeader("X-Inertia-Version", version)
			for key, value := range c.headers {
				client = client.WithHeader(key, value)
			}
			res := client.Get(c.path).AssertOK()
			if got := res.Header.Get("CDN-Cache-Control"); got != c.want {
				t.Fatalf("CDN-Cache-Control = %q, want %q", got, c.want)
			}
			body := strings.ReplaceAll(res.Body, `&`, "&")
			if strings.Contains(body, "?inertia") || strings.Contains(body, "&inertia") {
				t.Fatalf("the page url kept the inertia marker: %s", res.Body[:min(len(res.Body), 300)])
			}
		})
	}
}

func TestUnknownPathLandsOnTheNotFoundPage(t *testing.T) {
	tests.New(t).WithoutRedirects().Get("/no/such/page").AssertRedirect("/not-found")
}

func TestScriptsOptOutOfRocketLoader(t *testing.T) {
	body := tests.New(t).Get("/login").AssertOK().Body
	if strings.Contains(body, "<script>") || strings.Contains(body, "<script src") {
		t.Fatalf("a script tag kept Rocket Loader enabled")
	}
}

func TestRootPropsShareRequestOrigin(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ORIGIN": "https://dashboard.test"}))
	version := inertiaVersion(client)
	client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", version).
		Get("/not-found").
		AssertNotFound().
		AssertInertia("Error").
		AssertProp("origin", "https://dashboard.test")
}
