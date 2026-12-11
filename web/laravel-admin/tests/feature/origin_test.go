// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

const adminOrigin = "https://admin.example.test"

// Plan D5: the three token-free posts are guarded by the same-origin check.
func TestTokenFreePostsRequireSameOrigin(t *testing.T) {
	cases := []struct {
		path   string
		form   url.Values
		origin string
		want   int
	}{
		{"/lang", url.Values{"to": {"fr"}, "next": {"/"}}, "", http.StatusForbidden},
		{"/lang", url.Values{"to": {"fr"}, "next": {"/"}}, "https://evil.example", http.StatusForbidden},
		{"/lang", url.Values{"to": {"fr"}, "next": {"/"}}, adminOrigin, http.StatusSeeOther},
		{"/auth/logout", nil, "", http.StatusForbidden},
		{"/auth/logout", nil, adminOrigin, http.StatusFound},
	}
	for _, tc := range cases {
		t.Run(tc.path+" "+tc.origin, func(t *testing.T) {
			client := admintests.NewRig(t, adminauth.Owner, nil).Client
			if tc.origin != "" {
				client = client.WithHeader("Origin", tc.origin)
			}
			client.Post(tc.path, tc.form).AssertStatus(tc.want)
		})
	}
}
