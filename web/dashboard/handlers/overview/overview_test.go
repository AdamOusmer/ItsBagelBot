// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview_test

import (
	"testing"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/tests"
)

func delegateRig(t *testing.T) *tests.Rig {
	t.Helper()
	owner := consoletest.UniqueID()
	g := tests.NewRig(t, func(s *session.Session) {
		s.DelegateOf, s.DelegateLogin, s.Sections = owner, "owner", []string{"commands"}
	})
	g.AnswerState(t, `{"status":"free","active":true}`)
	return g
}

func TestDelegatesCannotOpenTheLiveStreams(t *testing.T) {
	g := delegateRig(t)
	g.Client.Get("/events").AssertUnauthorized()
	g.Client.Get("/overview/stream").AssertRedirect("/commands")
}

func TestDelegateLandsOnTheirFirstSection(t *testing.T) {
	delegateRig(t).Client.Get("/").AssertRedirect("/commands")
}

func TestAccessPageRedirectsToSettings(t *testing.T) {
	g := tests.NewRig(t, nil)
	g.AnswerState(t, `{"status":"free","active":true}`)
	g.Client.Get("/access").AssertRedirect("/settings")
}
