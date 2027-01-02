// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"
	"testing/synctest"
	"time"

	"ItsBagelBot/web/console/consoletest"
	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/swr"
	"ItsBagelBot/web/dashboard/services"
)

func requireStreamTitle(t *testing.T, lanes *services.OverviewLanes, want string) {
	t.Helper()
	meta, err := lanes.Stream.Await(t.Context())
	if err != nil || meta.Title != want {
		t.Fatalf("stream title = %q, error = %v, want %q", meta.Title, err, want)
	}
}

func TestOverviewLanesReuseExpiryAndBoardIsolation(t *testing.T) {
	board, neighbor := consoletest.UniqueID(), consoletest.UniqueID()
	synctest.Test(t, func(t *testing.T) {
		streamMetaKey := fabric.Key[services.StreamMeta]{Prefix: "stream-meta", Policy: swr.Policy{Fresh: time.Hour}}
		fab := fabric.New(2, "", nil, fabric.DashboardScopes())
		svc := &services.Services{Fabric: fab}
		fabric.Commit(fab, streamMetaKey, board, services.StreamMeta{Title: "first", OK: true})
		fabric.Commit(fab, streamMetaKey, neighbor, services.StreamMeta{Title: "other", OK: true})
		ctx := t.Context()

		first := svc.OverviewLanes(ctx, board)
		requireStreamTitle(t, first, "first")

		other := svc.OverviewLanes(ctx, neighbor)
		if other == first {
			t.Fatal("different boards shared one lanes value")
		}
		requireStreamTitle(t, other, "other")

		time.Sleep(2 * time.Second)
		if svc.OverviewLanes(ctx, board) != first {
			t.Fatal("lanes not reused before expiry")
		}

		time.Sleep(time.Second)
		fabric.Commit(fab, streamMetaKey, board, services.StreamMeta{Title: "second", OK: true})
		renewed := svc.OverviewLanes(ctx, board)
		if renewed == first {
			t.Fatal("lanes reused at expiry")
		}
		requireStreamTitle(t, renewed, "second")
		if svc.OverviewLanes(ctx, neighbor) == other {
			t.Fatal("board-b lanes survived past expiry")
		}
	})
}
