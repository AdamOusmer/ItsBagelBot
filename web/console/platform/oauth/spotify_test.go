// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/web/console/platform/oauth"
)

func TestSpotifyFeedback(t *testing.T) {
	const redirect = "https://dashboard.example/spotify/callback"
	for _, tc := range []struct {
		query, uri, failure string
	}{
		{"e=invalid_client", redirect, "invalid_client"},
		{"e=oauth", redirect, "oauth"},
		{"e=declined", "", "declined"},
		{"e=premium", redirect, "premium"},
		{"e=not_registered", redirect, "not_registered"},
		{"e=owner_premium", redirect, "owner_premium"},
		{"e=untrusted", redirect, ""},
		{"", "", "unconfigured"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			query, err := url.ParseQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if failure := oauth.SpotifyFeedback(query, tc.uri); failure != tc.failure {
				t.Errorf("got %q, want %q", failure, tc.failure)
			}
		})
	}
}
