//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/dashboard/bootstrap"
)

func newDevClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	env := consoletest.BaseEnv()
	env["LOCALES_DIR"] = "../../../locales"
	opts := bootstrap.Options()
	opts.Env, opts.Config = nil, nil
	return laraveltest.New(t, opts, laraveltest.Env(env)).WithoutRedirects()
}

func TestFixtureAccountIsSignedInWithoutBackends(t *testing.T) {
	client := newDevClient(t)
	client.Get("/login").AssertRedirect("/")
	client.Get("/").AssertOK().AssertInertia("Overview")
}

func TestARemovedGoveeKeyCanBeSavedAgain(t *testing.T) {
	client := newDevClient(t)
	client.PostJSON("/govee?/clearKey", map[string]any{}).AssertOK()
	client.PostJSON("/govee?/saveKey", map[string]any{"key": "typed-key"}).AssertExactJSON(map[string]any{"ok": true})
}

func TestCommandsPageServesFixtureRows(t *testing.T) {
	res := newDevClient(t).Get("/commands").AssertOK().AssertInertia("Commands")
	rows := res.Prop[[]map[string]any]("commands")
	for _, row := range rows {
		if row["name"] == "dice" {
			return
		}
	}
	t.Fatalf("commands %v, want the fixture dice command", rows)
}
