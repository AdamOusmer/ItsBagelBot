// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

// Original: web/admin/test/settings-endpoints.test.ts (POST /lang).
func TestLangEndpoint(t *testing.T) {
	cases := []struct {
		name   string
		form   url.Values
		status int
		next   string
		saved  string
	}{
		{"saves a locale and keeps the return path", url.Values{"to": {"fr"}, "next": {"/settings?tab=display"}}, http.StatusSeeOther, "/settings?tab=display", "fr"},
		{"an absolute return falls back to the root", url.Values{"to": {"fr"}, "next": {"https://example.net/"}}, http.StatusSeeOther, "/", "fr"},
		{"a protocol relative return falls back to the root", url.Values{"to": {"fr"}, "next": {"//example.net/"}}, http.StatusSeeOther, "/", "fr"},
		{"an empty return falls back to the root", url.Values{"to": {"fr"}, "next": {""}}, http.StatusSeeOther, "/", "fr"},
		{"an unknown locale is refused", url.Values{"to": {"xx"}}, http.StatusBadRequest, "", ""},
		{"a missing locale is refused", url.Values{}, http.StatusBadRequest, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := admintests.NewRig(t, adminauth.Moderator, nil).Client.WithHeader("Origin", adminOrigin)
			res := client.Post("/lang", tc.form).AssertStatus(tc.status)
			if tc.next != "" {
				res.AssertRedirect(tc.next)
			}
			if cookieMismatch(res.Cookie("locale"), tc.saved) {
				t.Fatalf("locale cookie = %v, want %q", res.Cookie("locale"), tc.saved)
			}
		})
	}
}

// Original: web/admin/test/settings-endpoints.test.ts (POST /cursor).
func TestCursorEndpoint(t *testing.T) {
	cases := []struct {
		name, contentType, body string
		status                  int
		saved                   string
	}{
		{"saves on", "application/json", `{"enabled":true}`, http.StatusNoContent, "1"},
		{"saves off", "application/json; charset=utf-8", `{"enabled":false}`, http.StatusNoContent, "0"},
		{"malformed JSON", "application/json", `{`, http.StatusBadRequest, ""},
		{"a missing setting", "application/json", `{}`, http.StatusBadRequest, ""},
		{"a non boolean setting", "application/json", `{"enabled":"true"}`, http.StatusBadRequest, ""},
		{"a plain text body", "text/plain", `{"enabled":true}`, http.StatusBadRequest, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := admintests.NewRig(t, adminauth.Moderator, nil).Client.WithHeader("Origin", adminOrigin)
			res := client.PostBody("/cursor", tc.contentType, []byte(tc.body)).AssertStatus(tc.status)
			if cookieMismatch(res.Cookie("bagel_cursor"), tc.saved) {
				t.Fatalf("cursor cookie = %v, want %q", res.Cookie("bagel_cursor"), tc.saved)
			}
		})
	}
}

func cookieMismatch(cookie *http.Cookie, want string) bool {
	if want == "" {
		return false
	}
	return cookie == nil || cookie.Value != want
}
