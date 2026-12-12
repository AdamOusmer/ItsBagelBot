// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"time"

	"ItsBagelBot/internal/analytics"
	"ItsBagelBot/internal/channelruntime"

	"ItsBagelBot/app/projector/hydration"
	"ItsBagelBot/app/projector/rpc"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/moderation"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/env/conf"
	"ItsBagelBot/pkg/health"
	"ItsBagelBot/pkg/svcboot"

	"github.com/nats-io/nats.go"
	"github.com/newrelic/go-agent/v3/newrelic"

	"go.uber.org/zap"
)

const (
	serviceName = "projector"
	queueGroup  = "projector-rpc"
	// Optional owner checks must finish before Kubernetes' one-second readiness timeout.
	dataTierHealthTimeout = 500 * time.Millisecond
)

var dataTierServices = []string{"admin", "users", "commands", "modules", "loyalty", "notifications", "overlays"}

type projectorTopics struct {
	stream            string
	users             string
	modules           string
	commands          string
	invalidate        string
	cacheInvalidate   string
	status            string
	dashboard         string
	live              string
	liveList          string
	streamInfo        string
	loyalty           string
	outgressSystem    string
	hydrationConcurr  int
	queryHydrationTTL time.Duration
	liveHydrationTTL  time.Duration
}

func loadTopics() projectorTopics {
	return projectorTopics{
		stream:            conf.StreamLaneSubject.Get(),
		users:             conf.ProjectionUsersSubject.Get(),
		modules:           conf.ProjectionModulesSubject.Get(),
		commands:          conf.ProjectionCommandsSubject.Get(),
		invalidate:        env.Get("NATS_PROJECTOR_TIER_INVALIDATE_SUBJECT", "internal.projector.tier.invalidate"),
		cacheInvalidate:   conf.CacheInvalidationPrefix.Get(),
		status:            env.Get("NATS_BROADCASTER_STATUS_SUBJECT", "rpc.broadcaster.status.get"),
		dashboard:         conf.ProjectorDashboardPrefix.Get(),
		live:              conf.BroadcasterLive.Get(),
		liveList:          env.Get("NATS_BROADCASTER_LIVE_LIST_SUBJECT", "rpc.broadcaster.live.list"),
		streamInfo:        env.Get("NATS_BROADCASTER_STREAM_INFO_SUBJECT", "rpc.broadcaster.stream_info.get"),
		loyalty:           conf.LoyaltyPrefix.Get(),
		outgressSystem:    conf.OutgressSystemSubject.Get(),
		hydrationConcurr:  env.GetInt("PROJECTOR_HYDRATION_CONCURRENCY", 8),
		queryHydrationTTL: env.GetDuration("PROJECTOR_QUERY_HYDRATION_TTL", 2*time.Hour),
		liveHydrationTTL:  env.GetDuration("PROJECTOR_LIVE_HYDRATION_TTL", projection.DefaultTTL),
	}
}

func main() {
	validate.CheckFloor = moderation.CheckFloor

	core, done := svcboot.NewCore(serviceName)
	defer done()
	log, ctx, nrApp := core.Log, core.Ctx, core.NR

	valkeyClient := svcboot.MustValkey(core)
	defer valkeyClient.Close()
	valkeyStore := projection.NewStore(valkeyClient)
	recorder := analytics.New(valkeyClient, log, nil)
	defer recorder.Close()

	nc, pub, sub := connectBus(core)
	defer nc.Close()
	defer func() { _ = pub.Close() }()
	defer func() { _ = sub.Close() }()

	topics := loadTopics()
	h := bus.NewInvalidations(nc, topics.cacheInvalidate, log)
	hydrator := hydration.New(valkeyStore, nc, projection.Subjects{
		Users:    topics.users,
		Modules:  topics.modules,
		Commands: topics.commands,
	}, topics.queryHydrationTTL, topics.liveHydrationTTL, topics.hydrationConcurr, log)
	projector := NewProjector(Deps{
		Runtime:           channelruntime.NewClient(valkeyStore, nc, topics.users),
		Store:             valkeyStore,
		NC:                nc,
		InvalidateSubject: topics.invalidate,
		Invalidations:     h,
		Hydrator:          hydrator,
		Loyalty:           newLoyaltyCounters(nc, topics.loyalty),
		Live:              valkeyStore,
		Owner:             newAutomationOwner(nc),
		Log:               log,
		Analytics:         recorder,
	})

	registerConsumers(ctx, consumerRuntime{nrApp: nrApp, sub: sub, log: log}, projector, topics.stream)
	go projector.SeedBoards(ctx)
	subscribeRPCs(rpcRuntime{
		nc: nc, store: valkeyStore, pub: pub, invalidations: h, hydrator: hydrator, nrApp: nrApp, log: log,
	}, topics)
	svcboot.ServeHealth(svcboot.Health{
		Log: log, NC: nc, Service: serviceName, QueueGroup: queueGroup, ListenAddr: core.ListenAddr,
	}, tierChecks(nc, sub)...)

	log.Info("projector ready",
		zap.String("status_subject", topics.status),
		zap.String("dashboard_subject", topics.dashboard),
		zap.String("stream_subject", topics.stream))

	core.Await()
}

func tierChecks(nc *nats.Conn, sub bus.Subscriber) []health.Check {
	checks := []health.Check{
		bus.LaneCheck("stream", sub),
	}
	for _, service := range dataTierServices {
		checks = append(checks, dataTierCheck(nc, service))
	}
	return checks
}

func dataTierCheck(nc *nats.Conn, service string) health.Check {
	check := bus.HealthProbe(nc, service)
	probe := check.Probe
	check.Probe = func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, dataTierHealthTimeout)
		defer cancel()
		return probe(ctx)
	}
	// Keep owner failures diagnostic so healthy projection paths stay available.
	return health.Degrades(check)
}

func connectBus(core svcboot.Core) (*nats.Conn, bus.Publisher, bus.Subscriber) {
	log := core.Log
	specs := []bus.StreamSpec{bus.DataStream, bus.DataDeadLetterStream}
	svcboot.FatalIf(log, bus.EnsureStreams(core.Ctx, core.NATSURL, specs, log), "failed to provision projector streams")

	sub, err := bus.NewSubscriber(core.NATSURL, serviceName, log)
	svcboot.FatalIf(log, err, "failed to connect subscriber")

	nc := svcboot.MustRPCConn(core, bus.RPCURL(core.NATSURL))
	svcboot.FatalIf(log, bus.WaitForStream(core.Ctx, core.NATSURL, bus.TwitchIngressStream), "stopped waiting for ingress stream")

	pub, err := bus.NewPublisher(core.NATSURL, log)
	svcboot.FatalIf(log, err, "failed to connect publisher")

	return nc, pub, sub
}

type consumerRuntime struct {
	nrApp *newrelic.Application
	sub   bus.Subscriber
	log   *zap.Logger
}

func registerConsumers(ctx context.Context, rt consumerRuntime, projector *Projector, streamTopic string) {
	bindings := []struct {
		subject string
		handle  func(*bus.Message) error
	}{
		{data.SubjectUserChanged, projector.HandleUserChanged},
		{data.SubjectUserDeleted, projector.HandleUserDeleted},
		{data.SubjectModuleChanged, projector.HandleModuleChanged},
		{data.SubjectCommandChanged, projector.HandleCommandChanged},
		{data.SubjectFetchChanged, projector.HandleFetchChanged},
		{data.SubjectAutomationChanged, projector.HandleAutomationChanged},
		{data.SubjectPoweredOverlayChanged, projector.HandlePoweredOverlayChanged},
		{data.SubjectTtsOverlayChanged, projector.handleTtsChanged},
		{data.SubjectOverlayChanged, projector.HandleOverlayChanged},
		{data.SubjectLoyaltyCounters, projector.HandleCounterBumps},
		{data.SubjectLoyaltyCounters + ".>", projector.HandleCounterBumps},
		{streamTopic, projector.HandleStreamEvent},
	}
	for _, b := range bindings {
		svcboot.FatalIf(rt.log, bus.Consume(ctx, rt.nrApp, rt.sub, b.subject, b.handle, rt.log),
			"failed to subscribe consumer: "+b.subject)
	}
}

type rpcRuntime struct {
	invalidations *bus.Invalidations
	nc            *nats.Conn
	store         *projection.Store
	pub           bus.Publisher
	hydrator      *hydration.Hydrator
	nrApp         *newrelic.Application
	log           *zap.Logger
}

func subscribeRPCs(rt rpcRuntime, topics projectorTopics) {
	svcboot.FatalIf(rt.log, rpc.SubscribeStatus(bus.RPCWiring{NC: rt.nc, Queue: queueGroup, App: rt.nrApp, Log: rt.log}, rpc.StatusConfig{Store: rt.store, Subject: topics.status, UsersTopic: topics.users, InvalidateSubject: topics.invalidate, Invalidations: rt.invalidations}),
		"failed to subscribe status rpc")
	svcboot.FatalIf(rt.log, rpc.SubscribeDashboard(bus.RPCWiring{NC: rt.nc, Queue: queueGroup, App: rt.nrApp, Log: rt.log}, rpc.DashboardConfig{Store: rt.store, Prefix: topics.dashboard, CommandsTopic: topics.commands, ModulesTopic: topics.modules, Invalidations: rt.invalidations, Hydrator: rt.hydrator}),
		"failed to subscribe dashboard projector rpc")
	svcboot.FatalIf(rt.log, rpc.SubscribeLive(bus.RPCWiring{NC: rt.nc, App: rt.nrApp, Queue: queueGroup, Log: rt.log}, rpc.LiveDependencies{
		Store: rt.store, Pub: rt.pub, Runtime: channelruntime.NewClient(rt.store, rt.nc, topics.users),
		ListSubject: topics.liveList, SystemSubject: topics.outgressSystem,
	}, topics.live),
		"failed to subscribe live rpc")
	svcboot.FatalIf(rt.log, rpc.SubscribeStreamInfo(rpc.StreamInfoDeps{
		NC: rt.nc, Store: rt.store, Subject: topics.streamInfo,
		QueueGroup: queueGroup, App: rt.nrApp, Log: rt.log,
	}), "failed to subscribe stream info rpc")
	svcboot.FatalIf(rt.log, rpc.SubscribePowered(bus.RPCWiring{NC: rt.nc, Queue: queueGroup, App: rt.nrApp, Log: rt.log}, rpc.PoweredConfig{Store: rt.store, Invalidations: rt.invalidations}),
		"failed to subscribe powered overlay rpc")
	svcboot.FatalIf(rt.log, rpc.SubscribeTts(bus.RPCWiring{NC: rt.nc, Queue: queueGroup, App: rt.nrApp, Log: rt.log}, rt.store, topics.users),
		"failed to subscribe tts overlay rpc")
}
