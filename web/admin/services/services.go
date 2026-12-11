// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"fmt"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.uber.org/zap"

	"ItsBagelBot/internal/adminauth"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/logger"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/fabric"
	"ItsBagelBot/web/dashboard/platform/rpc"

	"github.com/nats-io/nats.go"
	valkey_go "github.com/valkey-io/valkey-go"
)

const natsClientName = "console-admin"

type Services struct {
	Config  Config
	Log     *zap.Logger
	RPC     *rpc.Client
	Valkey  valkey_go.Client
	Fabric  *fabric.Fabric
	Staff   *adminauth.Client
	Catalog *kit.Catalog
	Ingress *Ingress
}

func New(env *config.Env, _ *laravel.App) *Services {
	cfg := LoadConfig(env)
	log := logger.New(cfg.AppEnv).Named(natsClientName)
	fatalIf(log, assertConfigSane(env), "config sanity")

	nc, err := bus.Connect(bus.RPCURL(cfg.NATSURL), natsClientName)
	fatalIf(log, err, "connect nats")
	hub, err := bus.ConnectHub(cfg.NATSHubURL, natsClientName+"-hub")
	fatalIf(log, err, "connect nats hub")
	client, err := pkgvalkey.NewClient(cfg.ValkeyAddr, cfg.ValkeyPassword)
	fatalIf(log, err, "connect valkey")
	catalog, err := kit.LoadCatalog(cfg.LocalesDir)
	fatalIf(log, err, "load locale catalogs")

	s, err := Assemble(cfg, log, Backends{NATS: nc, Hub: hub, Valkey: client, Catalog: catalog})
	fatalIf(log, err, "start cache invalidation listener")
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
		Config:  cfg,
		Log:     log,
		RPC:     rpcClient,
		Valkey:  b.Valkey,
		Fabric:  fab,
		Staff:   adminauth.New(b.NATS, adminauth.Config{AuthPrefix: cfg.Subjects.Auth, AuditPrefix: cfg.Subjects.Audit}),
		Catalog: b.Catalog,
		Ingress: newIngress(b.Hub, log, cfg.Subjects.Status),
	}, nil
}

func fatalIf(log *zap.Logger, err error, what string) {
	if err != nil {
		log.Error(what, zap.Error(err))
		fmt.Fprintf(os.Stderr, "%s: %v\n", what, err)
		os.Exit(1)
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
