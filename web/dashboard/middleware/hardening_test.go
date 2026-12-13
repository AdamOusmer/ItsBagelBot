// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package middleware_test

import (
	"net/http"
	"testing"

	"go.laravel.com/middleware"

	appmiddleware "ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/tests"
)

func TestGuardSkipsOnlyPublicPaths(t *testing.T) {
	cases := map[string]bool{
		"/login": true, "/stats": true, "/u/token": true, "/status": true,
		"/delegate/enter": false, "/commands": false, "/statsx": false,
	}
	for path, public := range cases {
		g := tests.NewRig(t, nil)
		g.AnswerState(t, `{"status":"free","active":true}`)
		g.Answer(t, g.Svc.Config.Subjects.Broadcaster, `{"banned":true}`)
		bounced := g.Client.Get(path).Header.Get("Location") == "/login?e=banned"
		if bounced == public {
			t.Errorf("%s bounced = %v", path, bounced)
		}
	}
}

func TestCSRFExemptsOnlyTheMailAndWebhookPaths(t *testing.T) {
	want := []string{"webhooks/*", "oauth/desktop/token", "u/*", "lang", "cursor", "auth/logout"}
	if len(appmiddleware.CSRFExcept) != len(want) {
		t.Fatalf("CSRFExcept = %v, want %v", appmiddleware.CSRFExcept, want)
	}
	for i, path := range want {
		if appmiddleware.CSRFExcept[i] != path {
			t.Errorf("CSRFExcept[%d] = %q, want %q", i, appmiddleware.CSRFExcept[i], path)
		}
	}
	_ = middleware.ValidateCSRFToken{Except: appmiddleware.CSRFExcept}
}

func TestCrossSitePostWithoutTokenIsRefused(t *testing.T) {
	client := tests.New(t).WithHeader("Sec-Fetch-Site", "cross-site")
	mismatch := client.PostJSON("/consent", map[string]string{"consent": "yes"}).AssertStatus(http.StatusForbidden)
	denied := client.PostJSON("/lang", map[string]string{"to": "en"}).AssertStatus(http.StatusForbidden)
	if mismatch.Header.Get("X-CSRF-Error") != "token-mismatch" || denied.Header.Get("X-CSRF-Error") != "" {
		t.Fatal("expected only the missing token to trigger the CSRF error header")
	}
}
