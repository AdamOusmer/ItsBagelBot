// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"errors"
	"math"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestEditWakesIdleDispatcherAndReturnsBeforeBacklogClears(t *testing.T) {
	ctx := t.Context()
	client := sqliteCommands(t, 1)
	seedChanges(t, client, 1)
	pub := stalledPublisher{Publisher: bustest.NewPublisher(), entered: make(chan struct{}), release: make(chan struct{})}
	repo := repository.NewCommands(client, pub, nil, zap.NewNop())
	defer repo.Close(ctx)
	defer close(pub.release)
	repo.StartPublications(ctx, nil)
	var view repository.CommandView
	in := spec("saved", "body", false, 0)
	in.Result = &view
	done := make(chan error, 1)
	go func() { _, err := repo.Restore(ctx, 1002, in, 9); done <- err }()
	select {
	case <-pub.entered:
	case <-time.After(750 * time.Millisecond):
		t.Fatal("commit did not wake the publication worker before the periodic scan")
	}
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("restore waited for an unrelated pending publication")
	}
	rows, err := repo.List(ctx, 1002)
	require.NoError(t, err)
	require.Equal(t, []repository.CommandView{view}, rows)
	require.EqualValues(t, 9, view.Uses)
}

type transientPublication struct {
	*bustest.Publisher
	failed atomic.Bool
}

func (p *transientPublication) PublishOwnedWithID(ctx context.Context, topic, id string, body []byte) error {
	if p.failed.CompareAndSwap(false, true) {
		return errors.New("publisher unavailable")
	}
	return p.Publisher.PublishOwnedWithID(ctx, topic, id, body)
}

func TestDispatcherRetriesTransientChangeWithoutAnotherEdit(t *testing.T) {
	ctx := t.Context()
	client := sqliteCommands(t, 1)
	pub := &transientPublication{Publisher: bustest.NewPublisher()}
	repo := repository.NewCommands(client, pub, nil, zap.NewNop())
	defer repo.Close(ctx)
	repo.StartPublications(ctx, nil)
	require.NoError(t, repo.Upsert(1001, spec("edit", "value", false, 0)))
	require.Eventually(t, func() bool {
		n, err := client.CommandPublication.Query().Count(ctx)
		return err == nil && n == 0
	}, 5*time.Second, 10*time.Millisecond)
	require.True(t, pub.failed.Load())
	require.Len(t, pub.On(data.SubjectCommandChanged), 1)
}

func TestMoveConfirmsOnlyItsOwnDeactivation(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	in := spec("original", "unchanged", false, 0)
	require.NoError(t, repo.Upsert(1002, in))
	row := client.Commands.Query().OnlyX(ctx)
	in.ExpectedID, in.ExpectedRev = row.ID, row.Revision
	seedChanges(t, client, 1)
	repo.StartPublications(ctx, func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		messages := pub.On(data.SubjectCommandChanged)
		require.Len(t, messages, 2)
		var event data.CommandChangedDTO
		require.NoError(t, codec.Unmarshal(messages[1].Payload, &event))
		require.EqualValues(t, 1002, event.UserID)
		require.False(t, event.IsActive)
		return commandsrpc.MoveReply{Position: req.Position, Rejected: rpc.CodeConflict}, nil
	})
	_, err := repo.Move(ctx, 1002, in, commandsrpc.ModuleChange{FromCommand: true, Alert: "followEnabled"})
	require.NoError(t, err)
}

func seedPendingMove(t *testing.T, client *ent.Client, user uint64, body []byte) int {
	t.Helper()
	ctx := t.Context()
	row := client.Commands.Create().SetUserID(user).SetName("pending").SetResponse("saved").SetIsActive(false).SetMoving(true).SaveX(ctx)
	return client.CommandMove.Create().SetUserID(user).SetCommandID(row.ID).SetRevision(row.Revision).SetActive(true).SetPayload(body).SaveX(ctx).ID
}

func TestMoveRecoveryIsolatesUnavailableOwnerAndCorruptPayload(t *testing.T) {
	ctx := t.Context()
	client, _, repo := setup(t)
	defer repo.Close(ctx)
	payload := []byte(`{"Change":{"automation_id":"source","revision":1}}`)
	blocked := seedPendingMove(t, client, 1001, payload)
	seedPendingMove(t, client, 1002, payload)
	malformed := seedPendingMove(t, client, 1003, []byte("{"))
	entered := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	repo.StartPublications(ctx, func(ctx context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		if req.Position == blocked {
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
			}
			return commandsrpc.MoveReply{}, context.DeadlineExceeded
		}
		return commandsrpc.MoveReply{Position: req.Position, Applied: true}, nil
	})
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("pending move not retried")
	}
	require.EventuallyWithT(t, func(check *assert.CollectT) {
		row, err := client.Commands.Query().Where(commands.UserIDEQ(1002)).Only(ctx)
		require.NoError(check, err)
		require.True(check, row.IsActive)
		require.False(check, row.Moving)
		bad, err := client.CommandMove.Get(ctx, malformed)
		require.NoError(check, err)
		require.EqualValues(check, math.MaxInt64, bad.LeaseUntil)
	}, time.Second, 10*time.Millisecond)
	require.True(t, client.CommandMove.GetX(ctx, blocked).LeaseUntil > 0)
}
