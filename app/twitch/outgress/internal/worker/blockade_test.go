// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package worker

import (
	"testing"

	"ItsBagelBot/internal/domain/rpc/manage"
)

func TestAlreadyBlockedStateSurvivesAPendingClobber(t *testing.T) {
	tests := []struct {
		name  string
		prior manage.SubState
		b     blockade
		want  bool
	}{
		{"still banned across a pending retry", manage.SubChatBanned, blockBanned, true},
		{"still revoked across a pending retry", manage.SubRevoked, blockRevoked, true},
		{"a genuinely fresh block", manage.SubPending, blockBanned, false},
		{"revoked still wins over a banned retry", manage.SubRevoked, blockBanned, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := alreadyBlockedState(tc.prior, tc.b); got != tc.want {
				t.Errorf("alreadyBlockedState(%q) = %v, want %v", tc.prior, got, tc.want)
			}
		})
	}
}

func TestBlockedState(t *testing.T) {
	for _, s := range []manage.SubState{manage.SubRevoked, manage.SubChatBanned} {
		if !blockedState(s) {
			t.Errorf("blockedState(%q) = false", s)
		}
	}
	for _, s := range []manage.SubState{manage.SubOK, manage.SubFailing, manage.SubPending, ""} {
		if blockedState(s) {
			t.Errorf("blockedState(%q) = true", s)
		}
	}
}
