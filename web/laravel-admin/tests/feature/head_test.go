// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

func TestHTMLOmitsFrameworkTitle(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		status int
	}{
		{name: "page", path: "/login", status: http.StatusOK},
		{name: "not found", path: "/missing/page/here", status: http.StatusNotFound},
	}
	g := admintests.NewRig(t, adminauth.Moderator, nil)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := g.Client.Get(tc.path).AssertStatus(tc.status).Body
			if strings.Contains(body, "<title") {
				t.Fatalf("%s HTML kept framework title:\n%s", tc.path, body)
			}
		})
	}
}
