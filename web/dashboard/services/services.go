// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"fmt"
	"os"

	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/logger"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/analytics"
	"ItsBagelBot/web/dashboard/platform/edgepurge"
	"ItsBagelBot/web/dashboard/platform/fabric"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"

	"github.com/nats-io/nats.go"
	valkey_go "github.com/valkey-io/valkey-go"
)

const natsClientName = "console-dashboard"

type Services struct {
	Config      Config
	Log         *zap.Logger
	RPC         *rpc.Client
	Valkey      valkey_go.Client
	Projection  *projection.Store
	Fabric      *fabric.Fabric
	Revocations *session.Revocations
	Analytics   *analytics.Counters
	Catalog     *kit.Catalog
	EdgePurger  *edgepurge.Purger
	identity    *Identity
}

func New(env *config.Env, app *laravel.App) *Services {
	cfg := LoadConfig(env)
	log := logger.New(env.String("APP_ENV", "production")).Named(natsClientName)

	fatalIf(log, assertConfigSane(env), "config sanity")
	for _, warning := range marketingWarnings(env) {
		log.Warn(warning)
	}

	nc, err := bus.Connect(bus.RPCURL(cfg.NATSURL), natsClientName)
	fatalIf(log, err, "connect nats")
	client, err := pkgvalkey.NewClient(cfg.ValkeyAddr, cfg.ValkeyPassword)
	fatalIf(log, err, "connect valkey")
	catalog, err := kit.LoadCatalog(cfg.LocalesDir)
	fatalIf(log, err, "load locale catalogs")

	s, err := Assemble(app, cfg, log, Backends{NATS: nc, Valkey: client, Catalog: catalog})
	fatalIf(log, err, "start cache invalidation listener")
	return s
}

type Backends struct {
	NATS    *nats.Conn
	Valkey  valkey_go.Client
	Catalog *kit.Catalog
}

func Assemble(app *laravel.App, cfg Config, log *zap.Logger, b Backends) (*Services, error) {
	rpcClient := rpc.NewClient(b.NATS)
	fab := fabric.New(cfg.L1CacheCapacity, cfg.InvalidationPrefix, rpcClient, fabric.DashboardScopes())
	if err := fab.Start(); err != nil {
		return nil, err
	}
	s := &Services{
		Config:      cfg,
		Log:         log,
		RPC:         rpcClient,
		Valkey:      b.Valkey,
		Projection:  projection.NewStore(b.Valkey),
		Fabric:      fab,
		Revocations: session.NewRevocations(b.Valkey, log),
		Analytics:   analytics.New(b.Valkey, log),
		Catalog:     b.Catalog,
	}
	zone := edgepurge.Zone{ID: cfg.EdgePurge.ZoneID, Token: cfg.EdgePurge.Token}
	s.EdgePurger = edgepurge.New(app, s.accountUsername, zone, log)
	s.identity = newIdentity(s)
	fab.OnRename(func(userID string, logins []string) {
		go s.EdgePurger.PurgeRenamedChannel(context.Background(), userID, logins...)
	})
	fab.OnLoyaltyFreeze(func(userID string) {
		go s.EdgePurger.ScheduleLeaderboardPurge(context.Background(), userID)
	})
	return s, nil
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

func (s *Services) Count(metric string, dims ...string) { s.Analytics.Count(metric, dims...) }
