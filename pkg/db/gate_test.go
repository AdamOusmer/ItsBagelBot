// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func fillQueryGate(t *testing.T) func() {
	t.Helper()
	held, release := make(chan struct{}, QueryConcurrency()), make(chan struct{})
	holderDone := make(chan error, QueryConcurrency())
	for range QueryConcurrency() {
		go func() {
			holderDone <- WithExec(context.Background(), func(context.Context) error {
				held <- struct{}{}
				<-release
				return nil
			})
		}()
	}
	for range QueryConcurrency() {
		<-held
	}
	return func() {
		close(release)
		for range QueryConcurrency() {
			require.NoError(t, <-holderDone)
		}
	}
}

func TestQueryGateBoundsConcurrentCallers(t *testing.T) {
	release := fillQueryGate(t)
	pool := openPingPool(t, newPingConnector())
	before := samplePool(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := WithExec(ctx, func(context.Context) error {
		t.Error("query ran while the gate was full")
		return nil
	})
	after := samplePool(pool)
	release()
	require.ErrorContains(t, err, "db concurrency gate")
	require.ErrorIs(t, err, context.DeadlineExceeded)

	delta := []int64{after.completed - before.completed, after.canceled - before.canceled, after.waiting - before.waiting}
	require.Equal(t, []int64{1, 1, 0}, delta)
	require.Greater(t, after.gateWait, before.gateWait)

	got, err := WithQuery(context.Background(), func(context.Context) (int, error) { return 7, nil })
	require.NoError(t, err)
	require.Equal(t, 7, got, "released slot must admit the next caller")
}

func TestFailedQueryReleasesSlot(t *testing.T) {
	failure := errors.New("query failed")
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for range QueryConcurrency() {
		_, err := WithQuery(ctx, func(context.Context) (int, error) { return 0, failure })
		require.ErrorIs(t, err, failure)
	}
	_, err := WithQuery(ctx, func(context.Context) (int, error) { return 8, nil })
	require.NoError(t, err, "failed query must still release its slot")
}

func TestQueryGateSkipsCanceledWorkWithAvailableCapacity(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := WithExec(ctx, func(context.Context) error {
		t.Fatal("canceled work reached the database")
		return nil
	})
	require.ErrorIs(t, err, context.Canceled)
}

func TestUncontendedQueryGateAllocations(t *testing.T) {
	ctx := context.Background()
	allocations := testing.AllocsPerRun(100, func() {
		if err := WithExec(ctx, func(context.Context) error { return nil }); err != nil {
			t.Fatal(err)
		}
	})
	require.Zero(t, allocations)
}
