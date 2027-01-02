// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/require"
)

func TestUpdateBytesWritesOnlyAnExistingKey(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := context.Background()
	at := Key{Name: "test:store:" + testUniqueKey(t), TTL: time.Minute}
	kv := NewKV(client)

	wrote, err := kv.UpdateBytes(ctx, at, []byte("a"))
	require.NoError(t, err)
	require.False(t, wrote)

	require.NoError(t, kv.SetBytes(ctx, at, []byte("a")))
	wrote, err = kv.UpdateBytes(ctx, at, []byte("b"))
	require.NoError(t, err)
	require.True(t, wrote)

	got, found, err := kv.ReadBytes(ctx, at.Name)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, []byte("b"), got)
}

func TestCASDocumentSwapSteps(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := context.Background()
	doc := CASDocument{Key: "test:store:" + testUniqueKey(t), TTL: time.Minute}

	steps := []struct {
		name, old, value string
		want             bool
	}{
		{"absent key with empty old", "", "1", true},
		{"present key with empty old", "", "2", false},
		{"matching old", "1", "3", true},
		{"stale old", "1", "4", false},
	}
	for _, step := range steps {
		swapped, err := doc.Swap(ctx, client, step.old, step.value)
		require.NoError(t, err, step.name)
		require.Equal(t, step.want, swapped, step.name)
	}
	for _, expected := range []string{"1", "3"} {
		deleted, err := doc.DeleteIfUnchanged(ctx, client, expected)
		require.NoError(t, err)
		require.Equal(t, expected == "3", deleted)
	}
}

func TestIncrementExisting(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := context.Background()
	at := Key{Name: "test:store:" + testUniqueKey(t), TTL: time.Minute}
	kv := NewKV(client)

	_, found, err := IncrementExisting(ctx, client, at.Name, 1)
	require.NoError(t, err)
	require.False(t, found)

	require.NoError(t, kv.SetBytes(ctx, at, []byte("5")))
	total, found, err := IncrementExisting(ctx, client, at.Name, 2)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 7, total)

	ttl, err := client.Do(ctx, client.B().Pttl().Key(at.Name).Build()).AsInt64()
	require.NoError(t, err)
	require.Positive(t, ttl)

	require.NoError(t, kv.SetBytes(ctx, at, []byte("text")))
	_, _, err = IncrementExisting(ctx, client, at.Name, 1)
	require.ErrorIs(t, err, ErrNotInteger)
}

func TestOwnerLockAcquireOrRenewAndReleaseHeld(t *testing.T) {
	client := valkeytest.Real(t)
	ctx := context.Background()
	name := "test:lock:" + testUniqueKey(t)
	a, b := NewOwnerLock(client, name, "a"), NewOwnerLock(client, name, "b")

	got, err := a.AcquireOrRenew(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, got)
	got, err = b.AcquireOrRenew(ctx, time.Minute)
	require.NoError(t, err)
	require.False(t, got)
	got, err = a.AcquireOrRenew(ctx, time.Minute)
	require.NoError(t, err)
	require.True(t, got)

	released, err := b.ReleaseHeld(ctx)
	require.NoError(t, err)
	require.False(t, released)
	released, err = a.ReleaseHeld(ctx)
	require.NoError(t, err)
	require.True(t, released)
}

func TestDueReservationPreservesConcurrentWake(t *testing.T) {
	ctx := t.Context()
	client := valkeytest.Real(t)
	index := DueIndex{Key: "test:due:" + testUniqueKey(t)}
	entry := DueEntry{Member: "job", After: time.Minute}
	notice := DueNotice{Member: entry.Member, Channel: index.Key}
	defer index.Remove(ctx, client, entry.Member)
	for _, delay := range []time.Duration{0, time.Hour} {
		require.NoError(t, index.LapseNow(ctx, client, notice))
		job, ok, err := index.Reserve(ctx, client, entry)
		require.NoError(t, err)
		require.True(t, ok)

		_, again, err := index.Reserve(ctx, client, entry)
		require.NoError(t, err)
		require.False(t, again)

		require.NoError(t, index.LapseNow(ctx, client, notice))
		require.NoError(t, job.Finish(ctx, client, delay))
		due, _, err := index.Lapsed(ctx, client, 1)
		require.NoError(t, err)
		require.Equal(t, []string{entry.Member}, due)
	}
}
