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

	"ItsBagelBot/web/dashboard/bootstrap"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/services"
)

const LocalesDir = "../../../../locales"

func BaseEnv() map[string]string {
	return map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "valkey",
		"FEATURE_STORE":        "memory",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SESSION_DRIVER":       "valkey",
		"SESSION_COOKIE":       "bagel_session",
		"SMS_SENDER":           "log",
		"WORKFLOW_STORE":       "memory",
		"LOCALES_DIR":          LocalesDir,
	}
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
	build := func(env *config.Env, app *laravel.App) *services.Services {
		client, err := pkgvalkey.NewClient(addr, "")
		if err != nil {
			t.Fatalf("valkey: %v", err)
		}
		catalog, err := kit.LoadCatalog(LocalesDir)
		if err != nil {
			t.Fatalf("locales: %v", err)
		}
		built, err := services.Assemble(services.LoadConfig(env), zap.NewNop(), services.Backends{App: app, NATS: conn, Valkey: client, Catalog: catalog})
		if err != nil {
			t.Fatalf("services: %v", err)
		}
		return built
	}
	with = append([]laraveltest.Option{laraveltest.Env(BaseEnv())}, with...)

	return laraveltest.New(t, bootstrap.OptionsWith(build), with...), conn
}
