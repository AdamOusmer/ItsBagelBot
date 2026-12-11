// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/tests"
)

func TestPagesRenderTheRequestLocale(t *testing.T) {
	cases := []struct {
		name, query, cookie, accept, want string
	}{
		{"valid query wins", "?lang=fr", "de", "es", "fr"},
		{"cookie without query", "", "de", "es", "de"},
		{"invalid query skips the cookie", "?lang=xx", "de", "es", "es"},
		{"default", "", "", "", "en"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := tests.New(t).WithHeader("Accept-Language", c.accept)
			if c.cookie != "" {
				client = client.WithCookie("locale", c.cookie)
			}
			body := client.Get("/login" + c.query).AssertOK().Body
			if !strings.Contains(body, `<html lang="`+c.want+`">`) {
				t.Fatalf("want lang %q in %.200s", c.want, body)
			}
		})
	}
}
