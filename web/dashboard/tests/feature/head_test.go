// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestHTMLCarriesAtMostOneTitle(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		status int
		titles int
	}{
		{name: "public view", path: "/login", status: http.StatusOK, titles: 1},
		{name: "not found", path: "/not-found", status: http.StatusNotFound, titles: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := tests.New(t).Get(tc.path).AssertStatus(tc.status).Body
			if got := strings.Count(body, "<title"); got != tc.titles {
				t.Fatalf("%s HTML has %d <title> tags, want %d:\n%s", tc.path, got, tc.titles, body)
			}
		})
	}
}
