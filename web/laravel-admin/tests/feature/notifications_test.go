// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

// Original: web/admin/src/routes/(admin)/notifications/+page.server.ts (Date.parse of the datetime-local value).
func TestNotificationExpiryParsesBrowserValues(t *testing.T) {
	cases := []struct {
		name, expires, want string
	}{
		{"datetime-local without seconds", "2026-12-31T10:00", `"expires_at":"2026-12-31T10:00:00Z"`},
		{"datetime-local with seconds", "2026-12-31T10:00:30", `"expires_at":"2026-12-31T10:00:30Z"`},
		{"date only", "2026-12-31", `"expires_at":"2026-12-31T00:00:00Z"`},
		{"RFC 3339 with an offset", "2026-12-31T10:00:00+02:00", `"expires_at":"2026-12-31T08:00:00Z"`},
		{"no expiry", "", ""},
		{"unparseable text sends nothing", "tomorrow", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := admintests.NewRig(t, adminauth.Admin, nil)
			subject := g.Svc.Config.Subjects.Notifications + ".send"
			g.Answer(t, subject, `{}`)
			g.Client.Post("/notifications?/send", url.Values{
				"scope": {"broadcast"}, "title": {"Hello"}, "body": {"World"}, "level": {"info"}, "expires_at": {tc.expires},
			})
			sent := strings.Join(g.Seen(subject), "\n")
			if tc.expires == "tomorrow" && sent != "" {
				t.Fatalf("an unparseable expiry reached the service: %s", sent)
			}
			if tc.want != "" && !strings.Contains(sent, tc.want) {
				t.Fatalf("sent %q, want it to contain %s", sent, tc.want)
			}
		})
	}
}
