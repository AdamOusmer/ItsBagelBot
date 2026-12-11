// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"
)

func TestDeployRoutes(t *testing.T) {
	kind := url.Values{"kind": {"release"}}
	runRoutes(t, []route{
		{name: "stream refused for admin", role: adminauth.Admin, path: "/deploys/1/stream", status: 403, json: map[string]any{"message": "forbidden"}},
		{name: "index redirects admin", role: adminauth.Admin, path: "/deploys", status: 302, location: "/"},
		{name: "new redirects admin", role: adminauth.Admin, path: "/deploys/new", status: 302, location: "/"},
		{name: "plan refused for admin", role: adminauth.Admin, path: "/deploys?/plan", form: kind, status: 403},
		{name: "start refused for admin", role: adminauth.Admin, path: "/deploys?/start", form: kind, status: 403},
		{name: "cancel refused for admin", role: adminauth.Admin, path: "/deploys/1?/cancel", form: url.Values{"run_id": {"1"}}, status: 403},
		{name: "cancel needs run id", role: adminauth.Owner, path: "/deploys/1?/cancel", form: url.Values{}, status: 400},
		{name: "unknown action", role: adminauth.Owner, path: "/deploys?/nope", form: url.Values{}, status: 404},
	})
}
