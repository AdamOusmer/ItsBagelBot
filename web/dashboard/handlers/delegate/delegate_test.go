// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package delegate_test

import (
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestInviteLinksThatCannotBeUsedReturnToSignIn(t *testing.T) {
	for _, c := range []struct {
		name  string
		reply string
		want  string
	}{
		{"an open invite", `{"owner_user_id":"7","owner_login":"owner","sections":["commands"]}`, "/auth/login"},
		{"a used invite", `{"owner_user_id":"7","owner_login":"owner","consumed":true}`, "/login?e=link"},
		{"an invite that no longer exists", `{"error":"not found","code":"not_found"}`, "/login?e=link"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := tests.NewRig(t, nil)
			g.Answer(t, g.Svc.Config.Subjects.Delegation+".get", c.reply)
			g.Client.Get("/delegate/accept?t=" + g.UID).AssertRedirect(c.want)
		})
	}
}
