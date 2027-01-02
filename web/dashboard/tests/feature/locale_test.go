// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestPagesRenderTheRequestLocale(t *testing.T) {
	cases := []struct {
		name, query, cookie, accept, want string
	}{
		{"valid query wins", "?lang=fr", "de", "es", "fr"},
		{"cookie without query", "", "de", "es", "de"},
		{"invalid query skips the cookie", "?lang=xx", "de", "es", "es"},
		{"default", "", "", "", "en"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := tests.New(t).WithHeader("Accept-Language", c.accept)
			if c.cookie != "" {
				client = client.WithCookie("locale", c.cookie)
			}
			body := client.Get("/login" + c.query).AssertOK().Body
			if !strings.Contains(body, `<html lang="`+c.want+`">`) {
				t.Fatalf("want lang %q in %.200s", c.want, body)
			}
		})
	}
}

func TestSignedInDashboardLocale(t *testing.T) {
	for _, tc := range []struct {
		name, saved, query, want string
		viewAs                   bool
	}{
		{"saved preference beats stale cookie", "it", "", "it", false},
		{"explicit query", "it", "?lang=fr", "fr", false},
		{"invalid query", "it", "?lang=xx", "it", false},
		{"missing preference", "", "", "en", false},
		{"staff view", "it", "?lang=fr", "en", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newRig := tests.NewRig
			if tc.viewAs {
				newRig = tests.NewViewAsRig
			}
			g := newRig(t, nil)
			g.AnswerState(t, `{"status":"paid","active":true,"locale":"`+tc.saved+`"}`)
			g.Answer(t, g.Svc.Config.Subjects.Dashboard+".voice_get", `{"reason":"no_plan"}`)
			res := g.Client.WithCookie("locale", "en").WithHeader("Accept-Language", "es").Get("/voice" + tc.query).AssertOK()
			res.AssertSee(`<html lang="` + tc.want + `">`)
			res.AssertInertia("Voice").AssertProp("locale", tc.want)
		})
	}
}

func TestLocaleCookieIsSecureOnlyOverTLS(t *testing.T) {
	for _, tc := range []struct {
		url    string
		secure bool
	}{
		{"http://example.com/login?lang=fr", false},
		{"https://example.com/login?lang=fr", true},
	} {
		t.Run(tc.url, func(t *testing.T) {
			sent := tests.New(t).Get(tc.url).AssertOK().Cookie("locale")
			if sent == nil {
				t.Fatal("no locale cookie")
			}
			if sent.Secure != tc.secure || sent.Path != "/" {
				t.Fatalf("locale cookie = %+v", sent)
			}
		})
	}
}
