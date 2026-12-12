// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/newrelic/go-agent/v3/newrelic"

	"ItsBagelBot/app/db/loyalty/ent"
	// Without the ent runtime import every write fails.
	_ "ItsBagelBot/app/db/loyalty/ent/runtime"
	"ItsBagelBot/app/db/loyalty/repository"
	"ItsBagelBot/app/db/loyalty/rpc"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/watchtime"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/env/conf"
	"ItsBagelBot/pkg/health"
	"ItsBagelBot/pkg/monitor"
	"ItsBagelBot/pkg/svcboot"
	"ItsBagelBot/pkg/svcboot/databoot"

	"go.uber.org/zap"
)

const (
	serviceName         = "loyalty"
	queueGroup          = "loyalty-rpc"
	counterBatchMessage = 128
)

// terminationGrace must match terminationGracePeriodSeconds in deploy/k8s/loyalty.yaml.
const (
	terminationGrace = 45 * time.Second
	preStopDrain     = 10 * time.Second
	exitReserve      = 5 * time.Second
	shutdownBudget   = terminationGrace - preStopDrain - exitReserve
)

func shutdownContext(signal context.Context, budget time.Duration) context.Context {
	ctx, cancel := context.WithCancelCause(context.Background())
	context.AfterFunc(signal, func() {
		time.AfterFunc(budget, func() { cancel(errShutdownBudget) })
	})
	return ctx
}

var errShutdownBudget = errors.New("shutdown budget exhausted")

type counterIntake struct {
	grouped  bus.Subscriber
	counters interface{ Close() error }
}

func (in counterIntake) stop(ctx context.Context, log *zap.Logger) {
	if err := closeWithin(ctx, in.grouped.Close); err != nil {
		log.Warn("loyalty: group subscriber shutdown failed", zap.Error(err))
	}
	if err := closeWithin(ctx, in.counters.Close); err != nil {
		log.Warn("loyalty: counter consumer shutdown failed", zap.Error(err))
	}
}

func closeWithin(ctx context.Context, closeFn func() error) error {
	done := make(chan error, 1)
	go func() { done <- closeFn() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

type consumerWiring struct {
	repo *repository.Loyalty
	log  *zap.Logger
}

func (w consumerWiring) register(ctx context.Context, nrApp *newrelic.Application, grouped bus.Subscriber) error {
	subs := []struct {
		name    string
		subject string
		handle  func(*bus.Message) error
	}{
		{"loyalty earned events", data.SubjectLoyaltyEarned, recordEarned(w.repo, w.log)},
		{"user deleted events", data.SubjectUserDeleted, accountEvents(accountChange{"deletion", w.repo.DeleteAccount}, w.log)},
		{"user lifecycle events", data.SubjectUserChanged, accountEvents(accountChange{"lifecycle", w.repo.RestoreUser}, w.log)},
	}
	for _, s := range subs {
		if err := bus.Consume(ctx, nrApp, grouped, s.subject, s.handle, w.log); err != nil {
			return fmt.Errorf("subscribe to %s: %w", s.name, err)
		}
	}
	return nil
}

func counterSubjects() []string {
	subjects := []string{data.SubjectLoyaltyCounters}
	for partition := range data.CounterPartitions {
		subjects = append(subjects, data.CounterSubject(uint64(partition)))
	}
	return subjects
}

type earnedProcessor interface {
	ApplyEarned(context.Context, data.LoyaltyEarnedDTO) error
}

func recordEarned(repo earnedProcessor, log *zap.Logger) func(*bus.Message) error {
	return loyaltyBatchHandler("earned", log, func(ctx context.Context, dto data.LoyaltyEarnedDTO, messageID string) error {
		if dto.UserID == 0 || len(dto.Entries) == 0 {
			return nil
		}
		dto.BatchID = batchIdentity(dto.BatchID, messageID)
		return repo.ApplyEarned(ctx, dto)
	})
}

type counterApplier interface {
	ApplyCounters(context.Context, string, []repository.CounterDelivery) error
}

func recordCounters(repo counterApplier, log *zap.Logger) bus.OrderedHandler {
	return func(ctx context.Context, batch bus.OrderedBatch) error {
		deliveries := make([]repository.CounterDelivery, len(batch.Messages))
		for i, msg := range batch.Messages {
			deliveries[i] = decodeCounterDelivery(msg, log)
		}
		return repo.ApplyCounters(ctx, batch.Subject, deliveries)
	}
}

func decodeCounterDelivery(msg *bus.Message, log *zap.Logger) repository.CounterDelivery {
	delivery := repository.CounterDelivery{Sequence: msg.StreamSequence()}
	if err := codec.Unmarshal(msg.Payload, &delivery.Event); err != nil {
		monitor.TxnLogger(msg.Context(), log).Warn("loyalty: bad counter payload", zap.Uint64("sequence", delivery.Sequence), zap.Error(err))
		delivery.Malformed = true
	}
	return delivery
}

func batchIdentity(batchID, messageID string) string {
	if batchID != "" {
		return batchID
	}
	return messageID
}

func loyaltyBatchHandler[T any](kind string, log *zap.Logger, apply func(context.Context, T, string) error) func(*bus.Message) error {
	return func(msg *bus.Message) error {
		log := monitor.TxnLogger(msg.Context(), log)
		var dto T
		if err := codec.Unmarshal(msg.Payload, &dto); err != nil {
			log.Warn("loyalty: bad "+kind+" payload", zap.Error(err))
			return nil
		}
		err := apply(msg.Context(), dto, msg.UUID)
		if errors.Is(err, repository.ErrInvalidInput) {
			log.Warn("loyalty: dropping invalid "+kind+" batch", zap.String("message_id", msg.UUID), zap.Error(err))
			return nil
		}
		return err
	}
}

type accountChange struct {
	payload string
	apply   func(ctx context.Context, userID uint64, accountCreatedAt int64) error
}

func accountEvents(change accountChange, log *zap.Logger) func(*bus.Message) error {
	return func(msg *bus.Message) error {
		var dto data.UserChangedDTO
		if err := codec.Unmarshal(msg.Payload, &dto); err != nil {
			log.Warn("loyalty: bad "+change.payload+" payload", zap.Error(err))
			return nil
		}
		return change.apply(msg.Context(), dto.UserID, dto.AccountCreatedAt)
	}
}

func main() {
	core, done := svcboot.NewCore(serviceName)
	defer done()
	log := core.Log
	shutdown := shutdownContext(core.Ctx, shutdownBudget)

	driver := databoot.MustEntDriver(core)
	client := ent.NewClient(ent.Driver(driver))
	defer func() { _ = client.Close() }()

	databoot.AutoMigrate(core.Ctx, log, func(ctx context.Context) error {
		return repository.MigrateSchema(ctx, client, driver.Dialect())
	})

	repo := repository.NewLoyalty(client, driver, core.NR, log)
	maintenanceDone := make(chan struct{})
	go func() { defer close(maintenanceDone); repo.MaintainReceipts(core.Ctx) }()
	defer func() { <-maintenanceDone }()
	vc := svcboot.MustValkey(core)
	defer vc.Close()
	repo.SetBalanceCache(vc)
	watchCtx, stopWatch := context.WithCancel(core.Ctx)
	watchDone := make(chan struct{})
	watchConsumer := watchtime.NewConsumer(vc, repo.ApplyWatchAward, log, watchtime.WithHistoryMaintenance(repo.PruneWatchHistory))
	svcboot.FatalIf(log, watchConsumer.Ensure(core.Ctx), "failed to initialize watch outbox consumer")
	go func() { defer close(watchDone); watchConsumer.Run(watchCtx) }()
	defer func() { stopWatch(); <-watchDone }()

	nc := svcboot.MustRPCConn(core, bus.RPCURL(core.NATSURL))
	defer nc.Close()
	h := bus.NewInvalidations(nc, conf.CacheInvalidationPrefix.Get(), log)
	repo.SetInvalidations(h)

	grouped, err := bus.NewSubscriber(core.NATSURL, serviceName, log)
	svcboot.FatalIf(log, err, "failed to connect group subscriber")
	var counterConsumer *bus.OrderedConsumer
	defer func() { counterIntake{grouped, counterConsumer}.stop(shutdown, log) }()

	svcboot.FatalIf(log, (consumerWiring{repo: repo, log: log}).register(core.Ctx, core.NR, grouped), "failed to subscribe to events")
	counterConsumer, err = bus.ConsumeOrdered(core.Ctx, bus.OrderedLaneConfig{
		URL: core.NATSURL, Group: serviceName, Subjects: counterSubjects(), MaxBatch: counterBatchMessage, App: core.NR, Log: log,
	}, recordCounters(repo, log))
	svcboot.FatalIf(log, err, "failed to consume counter partitions")

	loyaltyPrefix := conf.LoyaltyPrefix.Get()
	svcboot.FatalIf(log, rpc.Subscribe(rpc.Wiring{
		RPCWiring:     bus.RPCWiring{NC: nc, App: core.NR, Queue: queueGroup, Log: log},
		Repo:          repo,
		Invalidations: h,
		WatchStatus:   watchConsumer.Status,
	}, loyaltyPrefix),
		"failed to subscribe loyalty rpc")
	// The lane check must stay hard: a wedged consumer stops points accruing while health reads green.
	databoot.ServeHealth(databoot.Health{
		Health: svcboot.Health{
			Log: log, NC: nc, Service: serviceName, QueueGroup: queueGroup, ListenAddr: core.ListenAddr,
		},
		Pool: driver.DB(),
	}, bus.LaneCheck("data", grouped), bus.OrderedLaneCheck("counters", counterConsumer), health.Check{Name: "watchtime", Probe: watchConsumer.Check})

	log.Info("loyalty service ready",
		zap.String("loyalty_prefix", loyaltyPrefix),
	)

	core.Await()
}
