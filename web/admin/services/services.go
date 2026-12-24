// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.uber.org/zap"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/logger"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/boot"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/session"

	"github.com/nats-io/nats.go"
	valkey_go "github.com/valkey-io/valkey-go"
)

const natsClientName = "console-admin"

type Services struct {
	Config      Config
	Log         *zap.Logger
	RPC         *rpc.Client
	Valkey      valkey_go.Client
	Fabric      *fabric.Fabric
	Revocations *session.Revocations
	Staff       *adminauth.Client
	Catalog     *kit.Catalog
	Ingress     *Ingress
}

func New(env *config.Env, _ *laravel.App) *Services {
	cfg := LoadConfig(env)
	log := logger.New(cfg.AppEnv).Named(natsClientName)
	boot.FatalIf(log, assertConfigSane(env), "config sanity")

	nc, err := bus.Connect(bus.RPCURL(cfg.NATSURL), natsClientName)
	boot.FatalIf(log, err, "connect nats")
	hub, err := bus.ConnectHub(cfg.NATSHubURL, natsClientName+"-hub")
	boot.FatalIf(log, err, "connect nats hub")
	client, err := pkgvalkey.NewClient(cfg.ValkeyAddr, cfg.ValkeyPassword)
	boot.FatalIf(log, err, "connect valkey")
	catalog, err := kit.LoadCatalog(cfg.LocalesDir)
	boot.FatalIf(log, err, "load locale catalogs")

	s, err := Assemble(cfg, log, Backends{NATS: nc, Hub: hub, Valkey: client, Catalog: catalog})
	boot.FatalIf(log, err, "start cache invalidation listener")
	return s
}

type Backends struct {
	NATS    *nats.Conn
	Hub     *bus.Hub
	Valkey  valkey_go.Client
	Catalog *kit.Catalog
}

func Assemble(cfg Config, log *zap.Logger, b Backends) (*Services, error) {
	rpcClient := rpc.NewClient(b.NATS)
	fab := fabric.New(cfg.L1CacheCapacity, cfg.InvalidationPrefix, rpcClient, adminScopes())
	if err := fab.Start(); err != nil {
		return nil, err
	}
	return &Services{
		Config:      cfg,
		Log:         log,
		RPC:         rpcClient,
		Valkey:      b.Valkey,
		Fabric:      fab,
		Revocations: session.NewRevocations(b.Valkey, log),
		Staff:       adminauth.New(b.NATS, adminauth.Config{AuthPrefix: cfg.Subjects.Auth, AuditPrefix: cfg.Subjects.Audit}),
		Catalog:     b.Catalog,
		Ingress:     newIngress(b.Hub, log, cfg.Subjects.Status),
	}, nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
