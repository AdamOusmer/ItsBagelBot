// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/web/dashboard/platform/oauth"
)

func TestSpotifyFeedback(t *testing.T) {
	const redirect = "https://dashboard.example/spotify/callback"
	for _, tc := range []struct {
		query, uri, failure, warning string
	}{
		{"e=invalid_client", redirect, "invalid_client", ""},
		{"e=oauth", redirect, "oauth", ""},
		{"e=declined", "", "declined", ""},
		{"w=not_registered", redirect, "", "not_registered"},
		{"w=owner_premium", redirect, "", "owner_premium"},
		{"e=untrusted&w=untrusted", redirect, "", ""},
		{"", "", "unconfigured", ""},
	} {
		t.Run(tc.query, func(t *testing.T) {
			query, err := url.ParseQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			failure, warning := oauth.SpotifyFeedback(query, tc.uri)
			if failure != tc.failure || warning != tc.warning {
				t.Errorf("got (%q, %q), want (%q, %q)", failure, warning, tc.failure, tc.warning)
			}
		})
	}
}
