// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tests

import (
	"maps"
	"os"
	"testing"

	"github.com/nats-io/nats.go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/admin/bootstrap"
	"ItsBagelBot/web/admin/services"
	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/kit"
)

func adminEnv(natsURL, valkeyAddr string) map[string]string {
	env := maps.Clone(consoletest.BaseEnv())
	maps.Copy(env, map[string]string{
		"NATS_URL":                natsURL,
		"VALKEY_ADDR":             valkeyAddr,
		"ORIGIN":                  "https://admin.example.test",
		"TWITCH_REDIRECT_URI":     "https://admin.example.test/auth/callback",
		"DASHBOARD_PUBLIC_ORIGIN": "https://dashboard.example.test",
	})
	return env
}

func New(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	client, _ := NewWithNATS(t, with...)
	return client
}

func NewWithNATS(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, *nats.Conn) {
	addr := os.Getenv("VALKEY_TEST_ADDR")
	if addr == "" {
		t.Skip("VALKEY_TEST_ADDR not set: Valkey-backed tests run only against a local valkey-server")
	}
	conn := bustest.NATS(t)
	build := func(env *config.Env, _ *laravel.App) *services.Services {
		hub, err := bus.ConnectHub(conn.ConnectedUrl(), "console-admin-hub")
		if err != nil {
			t.Fatalf("hub: %v", err)
		}
		t.Cleanup(hub.Close)
		client, err := pkgvalkey.NewClient(addr, "")
		if err != nil {
			t.Fatalf("valkey: %v", err)
		}
		catalog, err := kit.LoadCatalog(consoletest.LocalesDir)
		if err != nil {
			t.Fatalf("locales: %v", err)
		}
		built, err := services.Assemble(services.LoadConfig(env), zap.NewNop(), services.Backends{NATS: conn, Hub: hub, Valkey: client, Catalog: catalog})
		if err != nil {
			t.Fatalf("services: %v", err)
		}
		return built
	}
	with = append([]laraveltest.Option{laraveltest.Env(adminEnv(conn.ConnectedUrl(), addr))}, with...)

	return laraveltest.New(t, bootstrap.OptionsWith(build), with...), conn
}
