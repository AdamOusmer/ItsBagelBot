// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commandpublication"
	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/cache"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type commandPipeline struct {
	*bustest.Publisher
	admitted    []string
	settled     []int
	reject      map[int]bool
	unconfirmed map[int]bool
}

func (p *commandPipeline) BeginConfirmed(ctx context.Context, event bus.Publication) (bus.PublishFuture, error) {
	p.admitted = append(p.admitted, event.ID)
	n := len(p.admitted)
	if p.reject[n] {
		return bus.PublishFuture{}, errors.New("admission rejected")
	}
	if p.unconfirmed[n] {
		return bus.BeginConfirmed(ctx, rejectChange{p.Publisher, make(chan string, 1)}, event)
	}
	return bus.BeginConfirmed(ctx, p.Publisher, event)
}

func (p *commandPipeline) watched() bus.Publisher {
	pub, hub := bus.WithInvalidations(p)
	hub.Watch(data.SubjectCommandChanged, func(cache.Event) {
		p.settled = append(p.settled, len(p.admitted))
	})
	return pub
}

func TestCommandClaimPipelinesInOrderAndRetainsOnlyFailedRows(t *testing.T) {
	client := sqliteCommands(t, 1)
	seedChanges(t, client, 5)
	ctx := t.Context()
	rows := client.CommandPublication.Query().Order(ent.Asc(commandpublication.FieldID)).AllX(ctx)
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = "command-change:" + strconv.Itoa(row.ID)
	}
	pub := &commandPipeline{Publisher: bustest.NewPublisher(), reject: map[int]bool{3: true}, unconfirmed: map[int]bool{2: true}}
	repo := repository.NewCommands(client, pub.watched(), nil, zap.NewNop())
	require.NoError(t, repo.Close(ctx))
	require.Equal(t, ids, pub.admitted)
	require.Equal(t, []int{3, 5, 5, 5, 5}, pub.settled)

	pending := client.CommandPublication.Query().AllX(ctx)
	require.Len(t, pending, 2)
	require.ElementsMatch(t, []int{rows[1].ID, rows[2].ID}, []int{pending[0].ID, pending[1].ID})
	for _, row := range pending {
		require.Positive(t, row.LeaseUntil)
	}
}

func TestCommandUsesRetryOnlyFailedConfirmation(t *testing.T) {
	client := sqliteCommands(t, 1)
	ctx := t.Context()
	var batch []repository.UseDelivery
	for i, name := range []string{"alpha", "bravo", "charlie"} {
		client.Commands.Create().SetUserID(1001).SetName(name).SetResponse("hi").SaveX(ctx)
		batch = append(batch, legacyDelivery(uint64(i+1), name, name, 1))
	}
	pub := &commandPipeline{Publisher: bustest.NewPublisher(), unconfirmed: map[int]bool{2: true}}
	repo := repository.NewCommands(client, pub.watched(), nil, zap.NewNop())
	require.NoError(t, repo.ApplyUses(ctx, data.SubjectCommandUsed, batch))
	require.NoError(t, repo.Close(ctx))
	attempts := pub.admitted
	require.Equal(t, []int{3, 3, 3, 4}, pub.settled)
	require.Len(t, attempts, 4)
	require.Equal(t, attempts[1], attempts[3])
	assertPublishedUses(t, pub.Publisher, 3)
	for _, row := range client.Commands.Query().AllX(ctx) {
		require.False(t, row.UsesDirty)
	}
}
