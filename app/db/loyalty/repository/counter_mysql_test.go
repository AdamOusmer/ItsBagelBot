// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/counter"
	"ItsBagelBot/app/db/loyalty/ent/counterentry"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/testdb"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const (
	replicaWriters  = 8
	writerBatches   = 40
	replicaChannels = 6
)

type innodbLocks struct{ deadlocks, timeouts int64 }

func observedLocks(d *testdb.ObservedDriver) innodbLocks {
	return innodbLocks{d.Deadlocks.Load(), d.Timeouts.Load()}
}

func loyaltyMySQL(t *testing.T, prefix string, options ...func(*mysql.Config)) *testdb.ObservedDriver {
	t.Helper()
	return testdb.Observe(testdb.MySQL(t, prefix, options...))
}

func mysqlReplica(t *testing.T, raw *testdb.ObservedDriver) *Loyalty {
	t.Helper()
	drv := raw.Driver
	client := ent.NewClient(ent.Driver(raw))
	require.NoError(t, MigrateSchema(t.Context(), client, drv.Dialect()))
	repo := NewLoyalty(client, drv, nil, zap.NewNop())
	return repo
}

type counterReplica struct {
	repo    *Loyalty
	subject string
	mu      sync.Mutex
	next    uint64
}

func counterMySQLReplica(t *testing.T, raw *testdb.ObservedDriver, subject string) *counterReplica {
	t.Helper()
	return &counterReplica{repo: mysqlReplica(t, raw), subject: subject}
}

func (c *counterReplica) apply(ctx context.Context, events ...data.CounterBumpedDTO) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	deliveries := sequencedCounters(c.next+1, events...)
	c.next += uint64(len(events))
	return c.repo.ApplyCounters(ctx, c.subject, deliveries)
}

func applyOnReplicas(ctx context.Context, replicas []*counterReplica, events []data.CounterBumpedDTO) []error {
	errs := make([]error, len(events))
	var wg sync.WaitGroup
	for i, event := range events {
		wg.Go(func() { errs[i] = replicas[i].apply(ctx, event) })
	}
	wg.Wait()
	return errs
}

func replicaChannel(replica, writer, batch int) uint64 {
	return uint64(1 + 2*((writer+batch)%replicaChannels) + replica)
}

func replicaBatch(replica, writer, batch int) data.CounterBumpedDTO {
	return data.CounterBumpedDTO{
		UserID: replicaChannel(replica, writer, batch),
		Bumps: []data.CounterBumpEntry{
			{Name: "deaths", Delta: 1},
			{Name: "hugs", Scope: data.CounterScopeViewer, ViewerID: uint64(1 + writer*writerBatches + batch), Delta: 1},
		},
	}
}

func flushReplica(replica int, p *counterReplica, errs chan<- error) {
	for writer := range replicaWriters {
		for batch := range writerBatches {
			errs <- p.apply(context.Background(), replicaBatch(replica, writer, batch))
		}
	}
}

func TestCounterMySQLReplicasFlushOtherChannelsWithoutLockConflicts(t *testing.T) {
	raw := loyaltyMySQL(t, "loyalty_counter_")
	replicas := []*counterReplica{counterMySQLReplica(t, raw, "replica.0"), counterMySQLReplica(t, raw, "replica.1")}
	before := observedLocks(raw)
	errs := make(chan error, len(replicas)*replicaWriters*writerBatches)
	var flushes sync.WaitGroup
	for replica, p := range replicas {
		flushes.Go(func() { flushReplica(replica, p, errs) })
	}
	flushes.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	after := observedLocks(raw)

	assert.Zero(t, after.deadlocks-before.deadlocks, "replicas flushing different channels deadlocked")
	assert.Zero(t, after.timeouts-before.timeouts, "replicas flushing different channels timed out on each other's row locks")
	var total, entries int64
	client := replicas[0].repo.client
	for _, row := range client.Counter.Query().Where(counter.Name("deaths")).AllX(t.Context()) {
		total += row.Value
	}
	for _, row := range client.CounterEntry.Query().Where(counterentry.Name("hugs")).AllX(t.Context()) {
		entries += row.Value
	}
	assert.EqualValues(t, len(replicas)*replicaWriters*writerBatches, total)
	assert.EqualValues(t, len(replicas)*replicaWriters*writerBatches, entries)
}

func TestCounterMySQLReplicasApplyOppositeEntryDeltasWithoutDeadlocks(t *testing.T) {
	raw := loyaltyMySQL(t, "loyalty_counter_signs_")
	replicas := []*counterReplica{counterMySQLReplica(t, raw, "replica.0"), counterMySQLReplica(t, raw, "replica.1")}
	seed := data.CounterBumpedDTO{UserID: 7, Bumps: []data.CounterBumpEntry{
		replicaEntryBump(1, 3), replicaEntryBump(2, 3), replicaEntryBump(3, 3),
	}}
	require.NoError(t, replicas[0].apply(t.Context(), seed))
	before := observedLocks(raw)
	const rounds = 16
	for range rounds {
		batches := []data.CounterBumpedDTO{
			{UserID: seed.UserID, Bumps: []data.CounterBumpEntry{
				replicaEntryBump(2, -1), replicaEntryBump(1, 2), replicaEntryBump(3, -5),
			}},
			{UserID: seed.UserID, Bumps: []data.CounterBumpEntry{
				replicaEntryBump(1, -1), replicaEntryBump(2, 2), replicaEntryBump(4, -5),
			}},
		}
		require.Equal(t, []error{nil, nil}, applyOnReplicas(t.Context(), replicas, batches))
	}
	after := observedLocks(raw)
	assert.Zero(t, after.deadlocks-before.deadlocks)
	assertMySQLReplicaEntryTotals(t, raw, [4]int64{3 + rounds, 3 + rounds, 0, 3})
}

func TestCounterMySQLNegativeBumpOnBucketAnotherReplicaCreatesDoesNotDeadlock(t *testing.T) {
	raw := loyaltyMySQL(t, "loyalty_counter_absent_")
	p := counterMySQLReplica(t, raw, "replica.0")
	seed := data.CounterBumpedDTO{UserID: 7, Bumps: []data.CounterBumpEntry{replicaEntryBump(500, 1), replicaEntryBump(1000, 1)}}
	require.NoError(t, p.apply(t.Context(), seed))
	gate, err := p.repo.client.Tx(t.Context())
	require.NoError(t, err)
	_, err = gate.CounterEntry.Query().Where(counterentry.ViewerID(500)).ForUpdate().Only(t.Context())
	require.NoError(t, err)
	before := observedLocks(raw)
	batch := data.CounterBumpedDTO{UserID: 7, Bumps: []data.CounterBumpEntry{replicaEntryBump(1, -1), replicaEntryBump(500, 1), replicaEntryBump(1000, 1)}}
	done := make(chan error, 1)
	finished := make(chan struct{})
	go func() {
		done <- p.apply(t.Context(), batch)
		close(finished)
	}()
	select {
	case <-finished:
		t.Fatal("batch passed locked viewer")
	case <-time.After(100 * time.Millisecond):
	}
	creator, err := p.repo.client.Tx(t.Context())
	require.NoError(t, err)
	defer creator.Rollback()
	err = creator.CounterEntry.Create().SetUserID(7).SetViewerID(1).SetName("hugs").SetValue(1).Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, gate.Commit())
	select {
	case <-finished:
	case <-time.After(200 * time.Millisecond):
	}
	_, creatorErr := creator.CounterEntry.Query().Where(counterentry.ViewerID(1000)).ForUpdate().Only(t.Context())
	require.NoError(t, <-done)
	require.NoError(t, creator.Commit())
	after := observedLocks(raw)
	assert.Equal(t, [2]any{nil, int64(0)}, [2]any{creatorErr, after.deadlocks - before.deadlocks})
}

func replicaEntryBump(viewerID uint64, delta int64) data.CounterBumpEntry {
	return data.CounterBumpEntry{Name: "hugs", Scope: data.CounterScopeViewer, ViewerID: viewerID, Delta: delta}
}

func assertMySQLReplicaEntryTotals(t *testing.T, raw *testdb.ObservedDriver, expected [4]int64) {
	t.Helper()
	var actual [4]int64
	client := ent.NewClient(ent.Driver(raw))
	rows := client.CounterEntry.Query().Where(counterentry.UserID(7), counterentry.Name("hugs")).Order(counterentry.ByViewerID()).AllX(t.Context())
	actual[3] = int64(len(rows))
	for i, row := range rows[:min(len(rows), 3)] {
		actual[i] = row.Value
	}
	assert.Equal(t, expected, actual)
}
