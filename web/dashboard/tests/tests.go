// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tests

import (
	"os"
	"testing"

	"ItsBagelBot/pkg/bus/bustest"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"github.com/nats-io/nats.go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.uber.org/zap"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/dashboard/bootstrap"
	"ItsBagelBot/web/dashboard/services"
)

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
	build := func(env *config.Env, app *laravel.App) *services.Services {
		client, err := pkgvalkey.NewClient(addr, "")
		if err != nil {
			t.Fatalf("valkey: %v", err)
		}
		catalog, err := kit.LoadCatalog(consoletest.LocalesDir)
		if err != nil {
			t.Fatalf("locales: %v", err)
		}
		built, err := services.Assemble(app, services.LoadConfig(env), zap.NewNop(), services.Backends{NATS: conn, Valkey: client, Catalog: catalog})
		if err != nil {
			t.Fatalf("services: %v", err)
		}
		return built
	}
	with = append([]laraveltest.Option{laraveltest.Env(consoletest.BaseEnv())}, with...)

	return laraveltest.New(t, bootstrap.OptionsWith(build), with...), conn
}
