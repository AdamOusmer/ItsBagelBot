// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"testing"

	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

func TestSignedOutInertiaVisitsLoadTheLoginDocument(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	version := inertiaVersion(client)
	for _, tc := range []struct{ path, target string }{
		{"/?inertia=", "/login"},
		{"/settings?inertia=", "/login?next=%2Fsettings"},
		{"/commands?tab=custom&inertia=", "/login?next=%2Fcommands%3Ftab%3Dcustom"},
		{"/login?e=revoked&inertia=", "/login?e=revoked"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).
				Get(tc.path).AssertStatus(http.StatusConflict).AssertHeader("X-Inertia-Location", tc.target)
		})
	}
}

func TestOverlaysRootSendsAlphaChannelsToTheHub(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"paid","active":true,"alpha":true}`)
	g.Client.Get("/overlays").AssertStatus(302).AssertRedirect("/overlays/hub")
}

func TestGoodbyeRendersOnlyForADeletedSignedOutAccount(t *testing.T) {
	signedOut := tests.New(t).WithoutRedirects()
	signedOut.WithCookie(session.DeletedCookie, "1").Get("/goodbye").AssertOK().AssertInertia("Public/Goodbye")
	signedOut.Get("/goodbye").AssertStatus(302).AssertRedirect("/login")
	tests.NewRig(t, nil).Client.WithCookie(session.DeletedCookie, "1").Get("/goodbye").AssertStatus(302).AssertRedirect("/")
}
