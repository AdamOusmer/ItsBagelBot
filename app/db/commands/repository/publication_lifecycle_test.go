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
	"ItsBagelBot/pkg/bus/bustest"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type deadlinePublisher struct {
	*bustest.Publisher
	deadline time.Time
}

func (p *deadlinePublisher) PublishOwnedWithID(ctx context.Context, subject, id string, payload []byte) error {
	p.deadline, _ = ctx.Deadline()
	return p.Publisher.PublishOwnedWithID(ctx, subject, id, payload)
}

func TestShutdownBoundsCommandPublicationBeforeClaimExpiry(t *testing.T) {
	client := sqliteCommands(t, 1)
	seedChanges(t, client, 1)
	pub := &deadlinePublisher{Publisher: bustest.NewPublisher()}
	repo := repository.NewCommands(client, pub, nil, zap.NewNop())
	require.NoError(t, repo.Close(t.Context()))
	require.False(t, pub.deadline.IsZero())
	require.LessOrEqual(t, time.Until(pub.deadline), 3*time.Second)
}

func TestCloseWaitsForDirectCommandPublication(t *testing.T) {
	client := sqliteCommands(t, 1)
	pub := stalledPublisher{Publisher: bustest.NewPublisher(), entered: make(chan struct{}), release: make(chan struct{})}
	repo := repository.NewCommands(client, pub, nil, zap.NewNop())
	done := make(chan error, 1)
	go func() {
		_, err := repo.Restore(t.Context(), 1001, spec("first", "saved", false, 0), 1)
		done <- err
	}()
	select {
	case <-pub.entered:
	case <-time.After(time.Second):
		t.Fatal("restore did not reach publisher")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	err := repo.Close(ctx)
	close(pub.release)
	require.NoError(t, <-done)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	_, err = repo.Restore(t.Context(), 1001, spec("second", "saved", false, 0), 2)
	require.NoError(t, err)
	require.Len(t, pub.On(data.SubjectCommandChanged), 1)
	require.NoError(t, repo.Close(t.Context()))
	require.Len(t, pub.On(data.SubjectCommandChanged), 2)
}

func TestStartPublicationsKeepsFirstMoveOwner(t *testing.T) {
	_, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	repo.StartPublications(ctx, func(_ context.Context, req commandsrpc.ModuleMove) (commandsrpc.MoveReply, error) {
		return commandsrpc.MoveReply{Position: req.Position, Rejected: rpc.CodeConflict}, nil
	})
	repo.StartPublications(ctx, nil)
	result, err := repo.Move(ctx, 1001, spec("reserved", "body", false, 0), commandsrpc.ModuleChange{AutomationID: "recipe", Revision: 1})
	require.NoError(t, err)
	require.Equal(t, rpc.CodeConflict, result.Rejected)
}
