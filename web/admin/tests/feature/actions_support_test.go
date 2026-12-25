// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/internal/adminauth"

	admintests "ItsBagelBot/web/admin/tests"
)

type exchange struct {
	name    string
	role    adminauth.Role
	env     map[string]string
	path    string
	form    url.Values
	replies map[string]string
	status  int
	json    map[string]any
	absent  []string
	sent    map[string]string
	unsent  []string
}

func runExchanges(t *testing.T, cases []exchange) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { runExchange(t, c) })
	}
}

func runExchange(t *testing.T, c exchange) {
	t.Helper()
	g := admintests.NewRig(t, c.role, nil, laraveltest.Env(c.env))
	for subject, reply := range c.replies {
		g.Answer(t, subject, reply)
	}
	client := g.Client.WithHeader("Accept", "application/json")
	res := client.Get(c.path)
	if c.form != nil {
		res = client.Post(c.path, c.form)
	}
	res.AssertStatus(c.status)
	for path, want := range c.json {
		res.AssertJSONPath(path, want)
	}
	for _, path := range c.absent {
		res.AssertJSONMissingPath(path)
	}
	assertSeen(t, g, c)
}

func assertSeen(t *testing.T, g *admintests.Rig, c exchange) {
	t.Helper()
	for subject, want := range c.sent {
		assertSent(t, g, subject, want)
	}
	for _, subject := range c.unsent {
		assertUnsent(t, g, subject)
	}
}

func assertSent(t *testing.T, g *admintests.Rig, subject, want string) {
	t.Helper()
	if got := strings.Join(g.Seen(subject), "\n"); !strings.Contains(got, want) {
		t.Fatalf("%s saw %q, want it to contain %s", subject, got, want)
	}
}

func assertUnsent(t *testing.T, g *admintests.Rig, subject string) {
	t.Helper()
	if got := g.Seen(subject); len(got) != 0 {
		t.Fatalf("%s was called: %v", subject, got)
	}
}
