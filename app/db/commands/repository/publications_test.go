// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type rejectChange struct {
	*bustest.Publisher
	ids chan string
}

func (p rejectChange) PublishOwnedWithID(_ context.Context, _, id string, _ []byte) error {
	p.ids <- id
	return errors.New("unavailable")
}

func TestCommandRenameResumesAfterPublisherRestart(t *testing.T) {
	client, pub, r := setup(t)
	ctx := t.Context()
	require.NoError(t, r.Upsert(1001, spec("before", "old", false, 0)))
	require.NoError(t, r.Close(ctx))
	down := rejectChange{pub, make(chan string, 2)}
	writer := repository.NewCommands(client, down, nil, zap.NewNop())
	require.NoError(t, writer.Rename(ctx, 1001, "before", spec("after", "new", false, 0)))
	require.NoError(t, writer.Close(ctx))
	pending := client.CommandPublication.Query().OnlyX(ctx)
	require.Equal(t, "command-change:"+strconv.Itoa(pending.ID), <-down.ids)
	restarted := repository.NewCommands(client, pub, nil, zap.NewNop())
	restarted.StartPublications(ctx, nil)
	require.Eventually(t, func() bool { return len(pub.On(data.SubjectCommandChanged)) == 2 }, 3*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool {
		n, err := client.CommandPublication.Query().Count(ctx)
		return err == nil && n == 0
	}, 3*time.Second, 10*time.Millisecond)
	require.NoError(t, restarted.Close(ctx))
	events := pub.On(data.SubjectCommandChanged)
	require.Len(t, events, 2)

	var event data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(events[1].Payload, &event))
	require.Equal(t, pending.ID, event.ChangeID)
	require.Equal(t, "before", event.PreviousName)
	require.Equal(t, "after", event.Name)
}

func TestCommandMutationRequiresPublicationIntent(t *testing.T) {
	client, pub, r := setup(t)
	ctx := t.Context()
	defer r.Close(ctx)
	row := client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("original").SaveX(ctx)
	unavailable := errors.New("outbox write rejected")
	client.CommandPublication.Use(func(ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(context.Context, ent.Mutation) (ent.Value, error) { return nil, unavailable })
	})
	result := new(repository.CommandView)
	edit := spec("hello", "changed", false, 0)
	edit.Result = result
	changes := []func() error{
		func() error { return r.Upsert(1001, edit) },
		func() error { return r.Rename(ctx, 1001, "hello", spec("other", "new", false, 0)) },
		func() error { return r.Delete(ctx, 1001, "hello") },
		func() error {
			_, err := r.SetActive(ctx, 1001, repository.CommandTarget{Name: "hello"}, false)
			return err
		},
		func() error { _, err := r.Restore(ctx, 1001, spec("new", "restore", false, 0), 7); return err },
	}
	for _, change := range changes {
		require.ErrorIs(t, change(), unavailable)
		require.Equal(t, row.Revision, client.Commands.Query().OnlyX(ctx).Revision)
		require.Zero(t, *result)
	}
	require.Empty(t, pub.On(data.SubjectCommandChanged))
}

func TestCommandSnapshotIgnoresCachedRowsAndRetainsDeletePosition(t *testing.T) {
	client, pub, writer := setup(t)
	reader := repository.NewCommands(client, bustest.NewPublisher(), nil, zap.NewNop())
	ctx := t.Context()
	defer reader.Close(ctx)
	defer writer.Close(ctx)
	require.NoError(t, writer.Upsert(1001, spec("hello", "one", false, 0)))
	_, err := reader.List(ctx, 1001)
	require.NoError(t, err)
	before, err := reader.Snapshot(ctx, 1001)
	require.NoError(t, err)
	require.Len(t, before.Commands, 1)
	require.NoError(t, writer.Delete(ctx, 1001, "hello"))
	after, err := reader.Snapshot(ctx, 1001)
	require.NoError(t, err)
	require.Empty(t, after.Commands)
	require.Greater(t, after.ChangeID, before.ChangeID)
	var event data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(pub.On(data.SubjectCommandChanged)[1].Payload, &event))
	require.Equal(t, event.ChangeID, after.ChangeID)
}

func TestCloseDrainsPastCorruptPublication(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	bad := client.CommandPublication.Create().SetPayload([]byte("{")).SaveX(ctx)
	seedChanges(t, client, 1)
	require.NoError(t, repo.Close(ctx))
	require.Len(t, pub.On(data.SubjectCommandChanged), 1)
	pending := client.CommandPublication.Query().OnlyX(ctx)
	require.Equal(t, bad.ID, pending.ID)
	require.Greater(t, pending.LeaseUntil, time.Now().UnixNano())
}

func seedChanges(t *testing.T, client *ent.Client, n int) {
	t.Helper()
	for i := range n {
		payload, err := codec.Marshal(data.CommandChangedDTO{UserID: 1001, CommandID: i + 1, Revision: 1, Name: "item" + strconv.Itoa(i)})
		require.NoError(t, err)
		client.CommandPublication.Create().SetPayload(payload).SaveX(t.Context())
	}
}

type stalledPublisher struct {
	*bustest.Publisher
	entered, release chan struct{}
	after            int
}

func (p stalledPublisher) PublishOwnedWithID(ctx context.Context, topic, id string, payload []byte) error {
	if len(p.On(topic)) == p.after {
		close(p.entered)
		select {
		case <-p.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return p.Publisher.PublishOwnedWithID(ctx, topic, id, payload)
}

func TestTimedOutPublicationKeepsOnlyUnconfirmedRows(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	require.NoError(t, repo.Close(ctx))
	seedChanges(t, client, 4)
	writer := repository.NewCommands(client, stalledPublisher{Publisher: pub, entered: make(chan struct{}), after: 4}, nil, zap.NewNop())
	require.NoError(t, writer.Upsert(1001, spec("later", "saved", false, 0)))
	require.Len(t, pub.On(data.SubjectCommandChanged), 4)
	row := client.CommandPublication.Query().OnlyX(ctx)
	var pending data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(row.Payload, &pending))
	require.Equal(t, "later", pending.Name)
	require.NoError(t, writer.Close(ctx))
}

func TestConcurrentPublishersRespectClaims(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	seedChanges(t, client, 1)
	stalled := stalledPublisher{Publisher: pub, entered: make(chan struct{}), release: make(chan struct{})}
	writer := repository.NewCommands(client, stalled, nil, zap.NewNop())
	finished := make(chan error, 1)
	go func() { finished <- writer.Close(ctx) }()
	select {
	case <-stalled.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("publisher did not start")
	}
	err := repo.Close(ctx)
	close(stalled.release)
	require.NoError(t, err)
	require.NoError(t, <-finished)
	require.Len(t, pub.On(data.SubjectCommandChanged), 1)
}

func TestDeliveryPreservesFutureCommandFields(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	pending := client.CommandPublication.Create().SetPayload([]byte(`{"user_id":1001,"command_id":1,"revision":1,"name":"hello","future":{"count":9007199254740993}}`)).SaveX(ctx)
	require.NoError(t, repo.Close(ctx))
	messages := pub.On(data.SubjectCommandChanged)
	require.Len(t, messages, 1)
	var event struct {
		ChangeID int `json:"change_id"`
		Future   struct {
			Count int64 `json:"count"`
		} `json:"future"`
	}
	require.NoError(t, codec.Unmarshal(messages[0].Payload, &event))
	require.Equal(t, pending.ID, event.ChangeID)
	require.Equal(t, int64(9007199254740993), event.Future.Count)
}

func TestSnapshotBeforeFirstCommitHasNoFutureCommands(t *testing.T) {
	client, repo := durableCommands(t, true)
	ctx := t.Context()
	inserted := make(chan error, 1)
	client.Commands.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			inserted <- repo.Upsert(1001, spec("new", "value", false, 0))
			return next.Query(ctx, q)
		})
	}))
	snapshot, err := repo.Snapshot(ctx, 1001)
	require.NoError(t, err)
	require.NoError(t, <-inserted)
	require.Zero(t, snapshot.ChangeID)
	require.Empty(t, snapshot.Commands)
	require.Positive(t, client.CommandWatermark.GetX(ctx, 1001).Position)
}
