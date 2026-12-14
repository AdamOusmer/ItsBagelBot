// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	// Without the ent runtime import every write fails.
	_ "ItsBagelBot/app/db/commands/ent/runtime"
	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/app/db/commands/rpc"
	"ItsBagelBot/internal/analytics"
	"ItsBagelBot/internal/domain/event/data"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/consumers"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/env/conf"
	"ItsBagelBot/pkg/health"
	"ItsBagelBot/pkg/svcboot"
	"ItsBagelBot/pkg/svcboot/databoot"

	"go.uber.org/zap"
)

const (
	serviceName      = "commands"
	queueGroup       = "commands-rpc"
	terminationGrace = 45 * time.Second
	preStopDrain     = health.DrainDelay
	exitReserve      = 5 * time.Second
	shutdownBudget   = terminationGrace - preStopDrain - exitReserve
)

type commandShutdown struct {
	closeIntake func()
	repo        *repository.Commands
	log         *zap.Logger
	started     <-chan time.Time
}

func (s commandShutdown) stop() {
	started := time.Now()
	select {
	case started = <-s.started:
	default:
	}
	ctx, cancel := context.WithDeadline(context.Background(), started.Add(shutdownBudget))
	defer cancel()
	intakeDone := make(chan struct{})
	go func() { s.closeIntake(); close(intakeDone) }()
	select {
	case <-intakeDone:
	case <-ctx.Done():
		s.log.Fatal("command intake shutdown budget exhausted", zap.Error(ctx.Err()))
	}
	if err := s.repo.Close(ctx); err != nil {
		s.log.Fatal("commands shutdown budget exhausted with workers still active", zap.Error(err))
	}
}

func deleteAllForUser(repo *repository.Commands, fetches *repository.Fetches, log *zap.Logger) func(*bus.Message) error {
	return consumers.OnAccountDeleted(serviceName, log, func(ctx context.Context, dto data.UserDeletedDTO, cutoff time.Time) error {
		if err := repo.EraseAccount(ctx, dto, cutoff); err != nil {
			return err
		}
		return fetches.DeleteAllForUser(ctx, dto.UserID, cutoff)
	})
}

func main() {
	validate.CheckFloor = moderation.CheckFloor

	core, done := svcboot.NewCore(serviceName)
	defer done()
	log := core.Log
	shutdownStarted := make(chan time.Time, 1)
	context.AfterFunc(core.Ctx, func() { shutdownStarted <- time.Now() })

	client, store := databoot.MustOpen(core, ent.NewClient, ent.Driver, func(ctx context.Context, client *ent.Client, _ string) error {
		return client.Schema.Create(ctx)
	})
	defer store.Close()

	n, closeIntake := svcboot.MustNATS(core)
	defer func() { _ = n.Pub.Close() }()

	recorder := analytics.New(svcboot.MustValkey(core), log, nil)
	defer recorder.Close()

	h := bus.NewInvalidations(n.RPC, conf.CacheInvalidationPrefix.Get(), log)
	pub := h.Publisher(n.Pub)
	repo := repository.NewCommands(client, pub, core.NR, log)
	repo.SetAnalytics(recorder)
	repo.SetAccountInstanceResolver(databoot.AccountInstance(n.RPC))
	// Must run before RPC and consumer traffic so a concurrent edit cannot race it.
	if err := store.Migrate(repo.BackfillBumpCounterFromTokens); err != nil {
		log.Error("bump_counter backfill failed; commands keep their prior (unset) bump_counter", zap.Error(err))
	}

	repo.StartPublications(core.Ctx, func(ctx context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		return bus.RequestJSONTimeout[commandsrpc.MoveReply](ctx, n.RPC, commandsrpc.ModuleMoveSubject, req, 2*time.Second)
	})

	fetches := repository.NewFetches(client, repository.NewFetchesFromEnv(log), pub, log)
	levels := analytics.NewLevelSource(analytics.Owner{
		Service: serviceName,
		Owned:   analytics.Owned{"custom.total", "custom.perm", "custom.flags", "custom.channels", "integrations.connected|fetch_key"},
		Seed:    repository.SeedAll(repo, fetches),
	})
	defer fetches.Close()

	svcboot.FatalIf(log, h.Changes(core.Ctx, n.Broadcast, data.SubjectCommandChanged, data.SubjectFetchChanged), "failed to subscribe changes")
	svcboot.FatalIf(log, bus.Consume(core.Ctx, core.NR, n.Grouped, data.SubjectUserDeleted, deleteAllForUser(repo, fetches, log), log), "failed to consume account deletion events")
	subjects := append(data.Partitions(data.CommandUseSubject), data.SubjectCommandUsed)
	ordered, err := bus.ConsumeOrdered(core.Ctx, bus.OrderedLaneConfig{
		URL: core.NATSURL, Group: serviceName, Subjects: subjects, MaxBatch: 64, App: core.NR, Log: log,
	}, databoot.Ordered(log, repo.ApplyUses))
	svcboot.FatalIf(log, err, "failed to consume command use partitions")
	stopIntake := func() {
		closeIntake()
		if err := ordered.Close(); err != nil {
			log.Warn("command use shutdown failed", zap.Error(err))
		}
	}
	defer (commandShutdown{stopIntake, repo, log, shutdownStarted}).stop()

	svcboot.FatalIf(log, levels.Serve(bus.RPCWiring{NC: n.RPC, App: core.NR, Queue: queueGroup, Log: log}), "failed to subscribe analytics levels rpc")

	wiring := rpc.Wiring{
		RPCWiring: bus.RPCWiring{NC: n.RPC, App: core.NR, Queue: queueGroup, Log: log},
		Commands:  repo,
		Fetches:   fetches,
	}

	subscribeRPC(wiring, log)
	store.ServeHealth(n.RPC, queueGroup, bus.LaneCheck("data", n.Grouped), bus.OrderedLaneCheck("uses", ordered))

	core.Await()
}

func subscribeRPC(wiring rpc.Wiring, log *zap.Logger) {
	projectionSubject := conf.ProjectionCommandsSubject.Get()
	if err := rpc.SubscribeProjection(wiring, projectionSubject); err != nil {
		log.Fatal("failed to subscribe projection rpc", zap.Error(err))
	}

	fetchesProjectionSubject := env.Get("NATS_INTERNAL_PROJECTION_COMMANDS_FETCHES_SUBJECT", "rpc.internal.projection.commands.fetches.get")
	if err := rpc.SubscribeFetchProjection(wiring, fetchesProjectionSubject); err != nil {
		log.Fatal("failed to subscribe fetches projection rpc", zap.Error(err))
	}

	commandsPrefix := conf.CommandsPrefix.Get()
	if err := rpc.SubscribeDashboard(wiring, commandsPrefix); err != nil {
		log.Fatal("failed to subscribe dashboard rpc", zap.Error(err))
	}
	if err := rpc.SubscribeFetchDashboard(wiring, commandsPrefix); err != nil {
		log.Fatal("failed to subscribe fetch dashboard rpc", zap.Error(err))
	}

	fetchKeySubject := conf.FetchKeyPrefix.Get() + ".get"
	if err := rpc.SubscribeFetchKey(wiring, fetchKeySubject); err != nil {
		log.Fatal("failed to subscribe fetch key rpc", zap.Error(err))
	}

	log.Info("commands RPC ready",
		zap.String("projection_subject", projectionSubject),
		zap.String("fetches_projection_subject", fetchesProjectionSubject),
		zap.String("commands_prefix", commandsPrefix),
		zap.String("fetch_key_subject", fetchKeySubject),
		zap.Bool("key_custody", wiring.Fetches.CustodyEnabled()),
	)
}
