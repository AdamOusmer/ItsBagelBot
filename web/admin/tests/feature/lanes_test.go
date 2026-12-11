// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"
)

func TestLaneRoutes(t *testing.T) {
	lane := url.Values{"stream": {"S"}, "consumer": {"C"}, "alias": {"A"}}
	runRoutes(t, []route{
		{name: "data is private and uncached", role: adminauth.Moderator, path: "/lanes/data", status: 200, headers: map[string]string{"Cache-Control": "private, no-store"}},
		{name: "alias refused for moderator", role: adminauth.Moderator, path: "/lanes?/alias", form: lane, status: 403},
		{name: "durable refused for moderator", role: adminauth.Moderator, path: "/lanes?/durable", form: lane, status: 403},
		{name: "delete refused for moderator", role: adminauth.Moderator, path: "/lanes?/delete", form: lane, status: 403},
		{name: "unknown action", role: adminauth.Admin, path: "/lanes?/nope", form: lane, status: 404},
	})
}
