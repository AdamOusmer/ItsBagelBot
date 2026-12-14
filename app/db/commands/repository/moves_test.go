// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestMoveReservationSurvivesLostReply(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	repo.StartPublications(ctx, func(context.Context, commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		return commandsrpc.MoveReply{}, context.DeadlineExceeded
	})
	in := spec("reserved", "restored", false, 0)
	_, err := repo.Move(ctx, 1001, in, commandsrpc.ModuleChange{Enabled: true, AutomationID: "recipe", Revision: 1})
	require.ErrorIs(t, err, context.DeadlineExceeded)
	pending := client.CommandMove.Query().OnlyX(ctx)
	require.False(t, client.Commands.Query().OnlyX(ctx).IsActive)
	require.Error(t, repo.Upsert(1001, in))
	_, err = repo.Move(ctx, 1001, spec("different", "other", false, 0), commandsrpc.ModuleChange{AutomationID: "other", Revision: 1})
	require.ErrorIs(t, err, repository.ErrCommandConflict)
	require.NoError(t, repo.Close(ctx))
	client.CommandMove.UpdateOneID(pending.ID).SetLeaseUntil(0).ExecX(ctx)
	restarted := repository.NewCommands(client, pub, nil, zap.NewNop())
	defer restarted.Close(ctx)
	restarted.StartPublications(ctx, func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		return commandsrpc.MoveReply{Position: pending.ID, Applied: req.Change.AutomationID == "recipe" && req.Position == pending.ID}, nil
	})
	require.Eventually(t, func() bool {
		row, err := client.Commands.Query().Only(ctx)
		return err == nil && row.IsActive && !row.Moving
	}, 3*time.Second, 20*time.Millisecond)
	require.Equal(t, pending.CommandID, client.Commands.Query().OnlyX(ctx).ID)
	require.Zero(t, client.CommandMove.Query().CountX(ctx))
}

func TestRefusedMovePreservesCommandIdentity(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	in := spec("original", "unchanged", false, 0)
	require.NoError(t, repo.Upsert(1001, in))
	before := client.Commands.Query().OnlyX(ctx)
	in.ExpectedID, in.ExpectedRev = before.ID, before.Revision
	repo.StartPublications(ctx, func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		return commandsrpc.MoveReply{Position: req.Position, Rejected: rpc.CodeConflict}, nil
	})
	result, err := repo.Move(ctx, 1001, in, commandsrpc.ModuleChange{FromCommand: true, Alert: "followEnabled"})
	require.NoError(t, err)
	require.Equal(t, rpc.CodeConflict, result.Rejected)
	row := client.Commands.Query().OnlyX(ctx)
	require.True(t, row.IsActive)
	require.Equal(t, before.ID, row.ID)
	require.Equal(t, before.Response, row.Response)
	require.ErrorIs(t, repo.Upsert(1001, in), repository.ErrCommandConflict)
}

func TestMoveCannotReserveCommandWithoutGuardedSource(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	repo.StartPublications(ctx, func(context.Context, commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		t.Error("unguarded conversion reached module owner")
		return commandsrpc.MoveReply{}, context.Canceled
	})
	in := spec("reserved", "body", false, 0)
	for _, change := range []commandsrpc.ModuleChange{{AutomationID: "recipe"}, {FromCommand: true, Alert: "followEnabled"}} {
		_, err := repo.Move(ctx, 1001, in, change)
		require.ErrorIs(t, err, repository.ErrCommandConflict)
	}
	require.Zero(t, client.CommandMove.Query().CountX(ctx))
	require.Zero(t, client.Commands.Query().CountX(ctx))
}

func TestMoveCannotDeleteOnAmbiguousApproval(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	in := spec("original", "body", false, 0)
	require.NoError(t, repo.Upsert(1001, in))
	before := client.Commands.Query().OnlyX(ctx)
	in.ExpectedID, in.ExpectedRev = before.ID, before.Revision
	repo.StartPublications(ctx, func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		return commandsrpc.MoveReply{Position: req.Position + 1, Applied: true}, nil
	})
	_, err := repo.Move(ctx, 1001, in, commandsrpc.ModuleChange{FromCommand: true, Alert: "followEnabled"})
	require.ErrorContains(t, err, "unconfirmed")
	require.ErrorIs(t, repo.Upsert(1001, in), repository.ErrCommandConflict)
	require.ErrorIs(t, repo.Delete(ctx, 1001, "original"), repository.ErrCommandConflict)
	require.ErrorIs(t, repo.DeleteAllForUser(ctx, 1001, before.CreatedAt.Add(time.Minute).In(time.FixedZone("west", -5*60*60))), repository.ErrCommandConflict)
	require.Equal(t, before.ID, client.CommandMove.Query().OnlyX(ctx).CommandID)
	require.True(t, client.Commands.GetX(ctx, before.ID).Moving)
}

func TestMoveFinishesAfterCallerDisconnects(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	caller, cancel := context.WithCancel(ctx)
	defer cancel()
	repo.StartPublications(ctx, func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		cancel()
		return commandsrpc.MoveReply{Position: req.Position, Applied: true}, nil
	})
	result, err := repo.Move(caller, 1001, spec("saved", "body", false, 0), commandsrpc.ModuleChange{AutomationID: "recipe", Revision: 1, Enabled: true})
	require.NoError(t, err)
	require.NotNil(t, result.Command)
	require.True(t, result.Command.IsActive)
	require.Zero(t, client.CommandMove.Query().CountX(ctx))
}

func TestLiveMoveExcludesOtherRecoveryWorkers(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	blocked := make(chan struct{})
	started := make(chan struct{}, 3)
	call := func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		started <- struct{}{}
		<-blocked
		return commandsrpc.MoveReply{Position: req.Position, Applied: true}, nil
	}
	repo.StartPublications(ctx, call)
	peer := repository.NewCommands(client, pub, nil, zap.NewNop())
	peer.StartPublications(ctx, call)
	defer peer.Close(ctx)
	done := make(chan error, 1)
	go func() {
		_, err := repo.Move(ctx, 1001, spec("recipe", "body", false, 0), commandsrpc.ModuleChange{AutomationID: "source", Revision: 1, Enabled: true})
		done <- err
	}()
	select {
	case <-started:
	case err := <-done:
		t.Fatalf("move failed before call: %v", err)
	}
	seedChanges(t, client, 1)

	start := time.Now()
	for len(pub.On(data.SubjectCommandChanged)) == 0 && time.Since(start) < 3*time.Second {
		time.Sleep(20 * time.Millisecond)
	}
	delivered := len(pub.On(data.SubjectCommandChanged)) > 0
	close(blocked)
	require.NoError(t, <-done)
	require.Empty(t, started)
	require.True(t, delivered)
}

func TestEraseAccountRetiresPendingMoveBeforeRecreation(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	epoch := int64(100)
	repo.SetAccountInstanceResolver(func(context.Context, uint64) (int64, error) { return epoch, nil })
	repo.StartPublications(ctx, func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		require.EqualValues(t, 100, req.AccountCreatedAt)
		return commandsrpc.MoveReply{}, context.DeadlineExceeded
	})
	in := spec("reserved", "new", false, 0)
	_, err := repo.Move(ctx, 1001, in, commandsrpc.ModuleChange{Enabled: true, AutomationID: "recipe", Revision: 1})
	require.ErrorIs(t, err, context.DeadlineExceeded)
	deleted := data.UserDeletedDTO{UserID: 1001, AccountCreatedAt: epoch}
	require.NoError(t, repo.EraseAccount(ctx, deleted, time.Time{}))
	require.Zero(t, client.CommandMove.Query().CountX(ctx))
	require.ErrorIs(t, repo.Upsert(1001, in), repository.ErrCommandConflict)
	epoch = 101
	require.NoError(t, repo.Upsert(1001, in))
	require.NoError(t, repo.EraseAccount(ctx, deleted, time.Now().Add(time.Minute)))
	require.Equal(t, epoch, client.Commands.Query().OnlyX(ctx).AccountCreatedAt)
}

func TestCommandSnapshotBackfillsLegacyStampOnce(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	require.NoError(t, repo.Upsert(1001, spec("legacy", "keep", false, 0)))
	epoch := time.Now().Add(-time.Minute).UnixMicro()
	calls := 0
	repo.SetAccountInstanceResolver(func(context.Context, uint64) (int64, error) { calls++; return epoch, nil })
	for range 2 {
		snapshot, err := repo.Snapshot(ctx, 1001)
		require.NoError(t, err)
		require.Len(t, snapshot.Commands, 1)
		require.Equal(t, epoch, snapshot.Commands[0].AccountCreatedAt)
	}
	require.Equal(t, 1, calls)
	require.Equal(t, epoch, client.Commands.Query().OnlyX(ctx).AccountCreatedAt)
}

func TestLegacyCommandOlderThanReplacementIsNotRebound(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	in := spec("legacy", "private", false, 0)
	require.NoError(t, repo.Upsert(1001, in))
	old := client.Commands.Query().OnlyX(ctx)
	epoch := old.CreatedAt.Add(time.Hour).UnixMicro()
	repo.SetAccountInstanceResolver(func(context.Context, uint64) (int64, error) { return epoch, nil })
	snapshot, err := repo.Snapshot(ctx, 1001)
	require.NoError(t, err)
	require.Empty(t, snapshot.Commands)
	in.ExpectedID, in.ExpectedRev = old.ID, old.Revision
	require.ErrorIs(t, repo.Upsert(1001, in), repository.ErrCommandConflict)
	require.Zero(t, client.Commands.GetX(ctx, old.ID).AccountCreatedAt)
}
