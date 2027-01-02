// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/db/admin/ent"
	_ "ItsBagelBot/app/db/admin/ent/runtime"
	"ItsBagelBot/app/db/admin/repository"
	"ItsBagelBot/app/db/admin/rollup"
	"ItsBagelBot/app/db/admin/rpc"
	"ItsBagelBot/internal/analytics"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/env/conf"
	"ItsBagelBot/pkg/svcboot"
	"ItsBagelBot/pkg/svcboot/databoot"

	"go.uber.org/zap"
)

const (
	serviceName = "admin"
	queueGroup  = "admin-rpc"
)

func main() {
	core, done := svcboot.NewCore(serviceName)
	defer done()
	client, store := databoot.MustOpen(core, ent.NewClient, ent.Driver, func(ctx context.Context, client *ent.Client, _ string) error {
		return client.Schema.Create(ctx)
	})
	defer store.Close()

	nc := svcboot.MustRPCConn(core, core.NATSRPCURL)
	defer nc.Close()
	vc := svcboot.MustValkey(core)
	repo := repository.New(client)
	w := rpc.Wiring{RPCWiring: bus.RPCWiring{NC: nc, App: core.NR, Queue: queueGroup, Log: core.Log}, Repo: repo, Analytics: analytics.NewReader(vc, analytics.RequestLevels(nc))}
	subscribe(w, client)
	seedStaff(core, client)
	go rollupAnalytics(core.Ctx, rollup.New(vc, repo, analytics.RequestLevels(nc)), core.Log)

	store.ServeHealth(nc, queueGroup)
	core.Log.Info("admin service ready")
	core.Await()
}

func subscribe(w rpc.Wiring, client *ent.Client) {
	svcboot.FatalIf(w.Log, rpc.SubscribeAdminAuth(w, client, conf.AdminAuthPrefix.Get(), conf.AdminAuditPrefix.Get()), "failed to subscribe staff and audit rpc")
	svcboot.FatalIf(w.Log, rpc.SubscribeAnalytics(w, client, conf.AdminAnalyticsSubject.Get()), "failed to subscribe analytics rpc")
	svcboot.FatalIf(w.Log, rpc.SubscribeActiveStaff(w, client, conf.AdminActiveStaffSubject.Get()), "failed to subscribe active staff rpc")
	svcboot.FatalIf(w.Log, rpc.SubscribeAuditDelivery(w, client, conf.AdminAuditAppendSubject.Get()), "failed to subscribe audit delivery rpc")
}

func seedStaff(core svcboot.Core, client *ent.Client) {
	seed := rpc.StaffSeed{
		Owners: parseIDs(env.Get("OWNER_BOOTSTRAP_IDS", "804932984")),
		Admins: parseIDs(env.Get("ADMIN_BOOTSTRAP_IDS", "")),
	}
	svcboot.FatalIf(core.Log, rpc.SeedStaff(core.Ctx, client, seed, core.Log), "failed to seed bootstrap staff")
}

func parseIDs(raw string) []uint64 {
	var ids []uint64
	for _, item := range strings.Split(raw, ",") {
		if id, err := strconv.ParseUint(strings.TrimSpace(item), 10, 64); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func rollupAnalytics(ctx context.Context, worker *rollup.Rollup, log *zap.Logger) {
	run := func() {
		if count, err := worker.Run(ctx, time.Now()); err != nil {
			log.Error("failed to roll up analytics", zap.Error(err))
		} else if count > 0 {
			log.Info("rolled up analytics", zap.Int("count", count))
		}
	}
	run()
	ticker := time.NewTicker(env.GetDuration("ADMIN_ANALYTICS_ROLLUP_INTERVAL", 15*time.Minute))
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}
