// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"testing"

	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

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
