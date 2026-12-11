// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"testing"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/laravel-admin/tests"
)

type route struct {
	name     string
	role     adminauth.Role
	path     string
	form     url.Values
	answers  func(g *admintests.Rig) map[string]string
	status   int
	location string
	headers  map[string]string
	json     map[string]any
}

func runRoutes(t *testing.T, cases []route) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := admintests.NewRig(t, c.role, nil)
			if c.answers != nil {
				for subject, reply := range c.answers(g) {
					g.Answer(t, subject, reply)
				}
			}
			client := g.Client.WithHeader("Accept", "application/json")
			res := client.Get(c.path)
			if c.form != nil {
				res = client.Post(c.path, c.form)
			}
			res.AssertStatus(c.status)
			if got := res.Header.Get("Location"); got != c.location {
				t.Fatalf("Location = %q, want %q", got, c.location)
			}
			for key, want := range c.headers {
				res.AssertHeader(key, want)
			}
			for path, want := range c.json {
				res.AssertJSONPath(path, want)
			}
		})
	}
}

func healthReplies(g *admintests.Rig) map[string]string {
	return map[string]string{g.Svc.Config.Subjects.Health + ".users": `{}`}
}

func TestHealthRoutes(t *testing.T) {
	runRoutes(t, []route{
		{name: "health lists every probe", role: adminauth.Moderator, path: "/health", answers: healthReplies, status: 200, json: map[string]any{"health.0.id": "users", "health.0.ok": true, "health.1.id": "admin", "health.1.ok": false}},
		{name: "healthz is public and uncached", role: adminauth.Moderator, path: "/healthz", status: 200, headers: map[string]string{"Cache-Control": "no-store"}},
		{name: "readyz is ready with NATS up", role: adminauth.Moderator, path: "/readyz", status: 200, headers: map[string]string{"Cache-Control": "no-store"}},
	})
}
