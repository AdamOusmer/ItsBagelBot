// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"math"
	"testing"

	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"

	"github.com/stretchr/testify/require"
)

func legacyDelivery(seq uint64, id, name string, count int64) repository.UseDelivery {
	return repository.UseDelivery{Sequence: seq, Event: data.CommandUsedDTO{UserID: 1001, BatchID: id, Name: name, Count: count}}
}

func TestLegacyUseCutoverReadsExistingReceiptsWithoutWritingNewOnes(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	row := client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("hello").SetUses(3).SaveX(ctx)
	client.CommandUseBatch.Create().SetID("already").SetUserID(1001).SetName("hello").SetCount(3).SaveX(ctx)
	old := legacyDelivery(4, "", "!hello", 3)
	old.MessageID = "already"
	batch := []repository.UseDelivery{old, legacyDelivery(5, "already", "hello", 4), legacyDelivery(6, "new", "hello", 2)}
	for range 2 {
		require.NoError(t, repo.ApplyUses(ctx, data.SubjectCommandUsed, batch))
	}
	require.EqualValues(t, 5, client.Commands.GetX(ctx, row.ID).Uses)
	require.Equal(t, 1, client.CommandUseBatch.Query().CountX(ctx))
	require.EqualValues(t, 6, client.DeliveryOffset.GetX(ctx, data.SubjectCommandUsed).LastSeq)
	require.Error(t, client.Commands.UpdateOneID(row.ID).SetUses(-1).Exec(ctx))
}

func TestLegacyUseSkipsOverflowAndAdvancesPastBadData(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	row := client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("hello").SetUses(math.MaxInt64 - 1).SaveX(ctx)
	batch := []repository.UseDelivery{legacyDelivery(1, "overflow", "hello", 2), legacyDelivery(2, "valid", "hello", 1), legacyDelivery(3, "negative", "hello", -1)}
	require.NoError(t, repo.ApplyUses(ctx, data.SubjectCommandUsed, batch))
	require.EqualValues(t, math.MaxInt64, client.Commands.GetX(ctx, row.ID).Uses)
	require.EqualValues(t, 3, client.DeliveryOffset.GetX(ctx, data.SubjectCommandUsed).LastSeq)
	require.Zero(t, client.CommandUseBatch.Query().CountX(ctx))
}

func TestOrderedUsesPreserveProducerBatchIncrements(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	defer repo.Close(ctx)
	for _, name := range []string{"a", "b", "c"} {
		client.Commands.Create().SetUserID(1001).SetName(name).SetResponse("r").SetUses(10).SaveX(ctx)
	}

	for i, pending := range []struct {
		name  string
		count int64
	}{{"a", 1}, {"b", 1}, {"c", 3}, {"deleted", 1}} {
		require.NoError(t, repo.ApplyUses(ctx, data.SubjectCommandUsed, []repository.UseDelivery{legacyDelivery(uint64(i+1), "batch-"+pending.name, pending.name, pending.count)}))
	}

	got := map[string]int64{}
	for _, row := range client.Commands.Query().AllX(ctx) {
		got[row.Name] = row.Uses
	}
	require.Equal(t, map[string]int64{"a": 11, "b": 11, "c": 13}, got)
}
