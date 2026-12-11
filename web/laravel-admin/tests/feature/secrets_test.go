// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"
)

func TestSecretRoutes(t *testing.T) {
	wrongPhrase := url.Values{"service": {"users"}, "confirm": {"nope"}}
	runRoutes(t, []route{
		{name: "page redirects admin", role: adminauth.Admin, path: "/secrets", status: 302, location: "/"},
		{name: "rotate refused for admin", role: adminauth.Admin, path: "/secrets?/rotate", form: wrongPhrase, status: 403},
		{name: "set refused for admin", role: adminauth.Admin, path: "/secrets?/set", form: wrongPhrase, status: 403},
		{name: "revoke refused for admin", role: adminauth.Admin, path: "/secrets?/revoke", form: wrongPhrase, status: 403},
		{name: "rotate needs the typed phrase", role: adminauth.Owner, path: "/secrets?/rotate", form: wrongPhrase, status: 400},
		{name: "set needs the typed phrase", role: adminauth.Owner, path: "/secrets?/set", form: wrongPhrase, status: 400},
		{name: "unknown action", role: adminauth.Owner, path: "/secrets?/nope", form: url.Values{}, status: 404},
	})
}
