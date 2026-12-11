// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package session_test

import (
	"testing"

	"ItsBagelBot/web/dashboard/platform/session"
)

func TestOwnerAccess(t *testing.T) {
	cases := []struct {
		name       string
		s          *session.Session
		owner, own bool
	}{
		{"signed out", nil, false, false},
		{"owner", &session.Session{UserID: "1"}, true, true},
		{"view-as", &session.Session{UserID: "1", ImpersonatorID: "9"}, true, false},
		{"delegate", &session.Session{UserID: "1", DelegateOf: "2"}, false, false},
	}
	for _, c := range cases {
		if got := session.HasOwnerAccess(c.s); got != c.owner {
			t.Errorf("%s: HasOwnerAccess = %v", c.name, got)
		}
		if got := session.IsSelfSignIn(c.s); got != c.own {
			t.Errorf("%s: IsSelfSignIn = %v", c.name, got)
		}
	}
}

func TestEffectiveID(t *testing.T) {
	if got := (&session.Session{UserID: "1"}).EffectiveID(); got != "1" {
		t.Errorf("owner board = %s", got)
	}
	if got := (&session.Session{UserID: "1", DelegateOf: "2"}).EffectiveID(); got != "2" {
		t.Errorf("delegate board = %s", got)
	}
}
