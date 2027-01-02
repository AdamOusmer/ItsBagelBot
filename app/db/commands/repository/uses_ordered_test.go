// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"testing"

	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	"github.com/stretchr/testify/require"
)

func useDelivery(id int, seq uint64) repository.UseDelivery {
	return repository.UseDelivery{Sequence: seq, Event: data.CommandUsedDTO{UserID: 1001, CommandID: id, Name: "hello", BatchID: "batch", Count: 3}}
}

func TestOrderedUseIdentityAndRecovery(t *testing.T) {
	for _, mysql := range []bool{false, true} {
		t.Run(map[bool]string{false: "SQLite", true: "MySQL"}[mysql], func(t *testing.T) {
			c, r := durableCommands(t, mysql)
			ctx := t.Context()
			subject := data.CommandUseSubject(1001)
			require.NoError(t, r.Upsert(1001, spec("hello", "v1", false, 0)))
			row := c.Commands.Query().OnlyX(ctx)
			require.NoError(t, r.Rename(ctx, 1001, "hello", spec("renamed", "v2", false, 0)))
			first := []repository.UseDelivery{useDelivery(row.ID, 2)}
			require.NoError(t, r.ApplyUses(ctx, subject, first))
			require.NoError(t, r.ApplyUses(ctx, subject, first))
			require.EqualValues(t, 3, c.Commands.GetX(ctx, row.ID).Uses)

			require.NoError(t, r.Delete(ctx, 1001, "renamed"))
			require.NoError(t, r.Upsert(1001, spec("hello", "replacement", false, 0)))
			next := c.Commands.Query().OnlyX(ctx)
			require.NotEqual(t, row.ID, next.ID)
			delayed := useDelivery(row.ID, 7)
			delayed.Event.BatchID = "delayed"
			require.NoError(t, r.ApplyUses(ctx, subject, []repository.UseDelivery{delayed}))
			require.Zero(t, c.Commands.GetX(ctx, next.ID).Uses)
			replacement := useDelivery(next.ID, 11)
			replacement.Event.BatchID = "replacement"
			require.NoError(t, r.ApplyUses(ctx, subject, []repository.UseDelivery{delayed, replacement}))
			require.EqualValues(t, 3, c.Commands.GetX(ctx, next.ID).Uses)
			require.Zero(t, c.CommandUseBatch.Query().CountX(ctx))
			require.EqualValues(t, 11, c.DeliveryOffset.GetX(ctx, subject).LastSeq)
		})
	}
}

func TestOrderedUsesDoNotAdvancePastReorderedInput(t *testing.T) {
	c, r := durableCommands(t, false)
	ctx := t.Context()
	subject := data.CommandUseSubject(1001)
	row := c.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("ok").SaveX(ctx)
	require.Error(t, r.ApplyUses(ctx, subject, []repository.UseDelivery{useDelivery(row.ID, 13), useDelivery(row.ID, 12)}))
	require.Zero(t, c.DeliveryOffset.Query().CountX(ctx))
	require.Zero(t, c.Commands.GetX(ctx, row.ID).Uses)
}

func TestOrderedUsesRefuseRecreatedStream(t *testing.T) {
	c, r := durableCommands(t, false)
	ctx := t.Context()
	subject := data.CommandUseSubject(1001)
	row := c.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("ok").SaveX(ctx)
	first := useDelivery(row.ID, 13)
	first.StreamCreated = 123
	require.NoError(t, r.ApplyUses(ctx, subject, []repository.UseDelivery{first}))
	restarted := useDelivery(row.ID, 1)
	restarted.StreamCreated = 456
	require.ErrorContains(t, r.ApplyUses(ctx, subject, []repository.UseDelivery{restarted}), "stream replaced")
	require.EqualValues(t, 13, c.DeliveryOffset.GetX(ctx, subject).LastSeq)
	require.EqualValues(t, 3, c.Commands.GetX(ctx, row.ID).Uses)
}

func TestOrderedUseAcceptsOnlyTheIdentityForItsLane(t *testing.T) {
	c, r := durableCommands(t, false)
	ctx := t.Context()
	row := c.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("ok").SaveX(ctx)
	idOnly := repository.UseDelivery{Sequence: 10, Event: data.CommandUsedDTO{UserID: 1001, CommandID: row.ID, Count: 2}}
	require.NoError(t, r.ApplyUses(ctx, data.SubjectCommandUsed, []repository.UseDelivery{useDelivery(row.ID, 1)}))
	require.NoError(t, r.ApplyUses(ctx, data.CommandUseSubject(1002), []repository.UseDelivery{idOnly}))
	require.NoError(t, r.ApplyUses(ctx, data.CommandUseSubject(1001), []repository.UseDelivery{legacyDelivery(1, "legacy", "hello", 4), idOnly}))
	require.EqualValues(t, 2, c.Commands.GetX(ctx, row.ID).Uses)
	require.Zero(t, c.CommandUseBatch.Query().CountX(ctx))
}

func TestOrderedUseRejectsLegacyOffsetOlderThanStream(t *testing.T) {
	c, r := durableCommands(t, false)
	ctx := t.Context()
	subject := data.CommandUseSubject(1001)
	row := c.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("ok").SaveX(ctx)
	c.DeliveryOffset.Create().SetID(subject).SetLastSeq(50).SetUpdatedAt(10).SaveX(ctx)
	first := useDelivery(row.ID, 1)
	first.StreamCreated = 20_000_000_000
	require.ErrorContains(t, r.ApplyUses(ctx, subject, []repository.UseDelivery{first}), "reconcile offset")
	require.EqualValues(t, 50, c.DeliveryOffset.GetX(ctx, subject).LastSeq)
	current := useDelivery(row.ID, 51)
	current.StreamCreated = 5_000_000_000
	require.NoError(t, r.ApplyUses(ctx, subject, []repository.UseDelivery{current}))
	require.Equal(t, current.StreamCreated, c.DeliveryOffset.GetX(ctx, subject).StreamCreated)
}
