// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/enttest"
	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/internal/testdb"

	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.uber.org/zap"
)

func setup(t *testing.T) (*ent.Client, *bustest.Publisher, *repository.Commands) {
	t.Helper()

	client := sqliteCommands(t, 1)

	pub := bustest.NewPublisher()

	return client, pub, repository.NewCommands(client, pub, nil, zap.NewNop())
}

func sqliteCommands(t *testing.T, connections int) *ent.Client {
	t.Helper()
	return testdb.Open(t, "commandsent", func(d, dsn string) *ent.Client {
		driver, err := entsql.Open(d, dsn)
		require.NoError(t, err)
		driver.DB().SetMaxOpenConns(connections)
		return enttest.NewClient(t, enttest.WithOptions(ent.Driver(driver)))
	})
}

func spec(name, response string, streamOnlineOnly bool, cooldown uint) repository.CommandSpec {
	return repository.CommandSpec{
		Name:             name,
		Response:         response,
		IsActive:         true,
		StreamOnlineOnly: streamOnlineOnly,
		Perm:             "everyone",
		Cooldown:         cooldown,
	}
}

func TestUpsertCommitsEachSequentialEdit(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	repo.Upsert(1001, spec("!hello", "draft one", false, 0))
	repo.Upsert(1001, spec("!hello", "draft two", false, 0))
	repo.Upsert(1001, spec("!hello", "final wording", true, 0))

	repo.Close(ctx)

	rows := client.Commands.Query().AllX(ctx)
	require.Len(t, rows, 1)
	assert.Equal(t, "final wording", rows[0].Response)
	assert.True(t, rows[0].StreamOnlineOnly)

	require.Len(t, pub.On(data.SubjectCommandChanged), 3)
}

func TestClosePersistsAcknowledgedEditsWithCanceledUseDrain(t *testing.T) {
	client, pub, repo := setup(t)
	require.NoError(t, repo.Upsert(1001, spec("hello", "saved", false, 0)))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	repo.Close(ctx)
	assert.Equal(t, "saved", client.Commands.Query().OnlyX(t.Context()).Response)
	assert.Len(t, pub.On(data.SubjectCommandChanged), 1)
}

func TestUpsertNormalizesMultiLineResponse(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Upsert(1001, spec("!multi", "line one  \r\n\r\nline two\r\nline three", false, 0)))

	repo.Close(ctx)

	rows := client.Commands.Query().AllX(ctx)
	require.Len(t, rows, 1)
	assert.Equal(t, "line one\nline two\nline three", rows[0].Response)
}

func TestUpsertRefusesInvalidSpecs(t *testing.T) {
	overlongUserCooldown := userCooldownSpec("!lurk")
	overlongUserCooldown.UserCooldown = 86401

	for _, tc := range []struct {
		name string
		spec repository.CommandSpec
	}{
		{"rejects too many lines", spec("!multi", "1\n2\n3\n4\n5\n6", false, 0)},
		{"rejects a user cooldown over one day", overlongUserCooldown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _, repo := setup(t)
			ctx := context.Background()

			assert.Error(t, repo.Upsert(1001, tc.spec))

			repo.Close(ctx)
			assert.Zero(t, client.Commands.Query().CountX(ctx))
		})
	}
}

func TestDeleteIsImmediateAndAnnounced(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	repo.Upsert(1001, spec("!hello", "hi chat", false, 0))
	repo.Close(ctx)

	repo2 := repository.NewCommands(client, pub, nil, zap.NewNop())
	defer repo2.Close(ctx)

	require.NoError(t, repo2.Delete(ctx, 1001, "!hello"))

	assert.Equal(t, 0, client.Commands.Query().CountX(ctx))

	events := pub.On(data.SubjectCommandChanged)
	require.NotEmpty(t, events)

	var dto data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(events[len(events)-1].Payload, &dto))
	assert.True(t, dto.Deleted)
}

func TestRestoreOntoLiveCommandLeavesItUntouched(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Upsert(1001, spec("!hello", "live wording", false, 5)))
	repo.Close(ctx)

	before := pub.On(data.SubjectCommandChanged)

	repo2 := repository.NewCommands(client, pub, nil, zap.NewNop())
	defer repo2.Close(ctx)

	restored, err := repo2.Restore(ctx, 1001, spec("!hello", "restored wording", true, 99), 42)
	require.NoError(t, err)
	assert.False(t, restored)

	row := client.Commands.Query().OnlyX(ctx)
	assert.Equal(t, "live wording", row.Response)
	assert.False(t, row.StreamOnlineOnly)
	assert.Equal(t, uint(5), row.Cooldown)
	assert.Equal(t, int64(0), row.Uses)

	assert.Len(t, pub.On(data.SubjectCommandChanged), len(before))
}

func TestRestoreAppliesUsesOnlyWhenCreating(t *testing.T) {
	for _, tc := range []struct {
		name     string
		existing *int64
		want     int64
		created  bool
	}{
		{name: "missing row takes restored uses", want: 30, created: true},
		{name: "live row keeps its counter", existing: new(int64(7)), want: 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _, repo := setup(t)
			ctx := context.Background()
			defer repo.Close(ctx)
			if tc.existing != nil {
				client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("old").SetUses(*tc.existing).SaveX(ctx)
			}

			created, err := repo.Restore(ctx, 1001, spec("!hello", "back", false, 0), 30)

			require.NoError(t, err)
			assert.Equal(t, tc.created, created)
			row := client.Commands.Query().OnlyX(ctx)
			assert.Equal(t, tc.want, row.Uses)
			assert.False(t, row.CreatedAt.IsZero())
		})
	}
}

func TestBulkUpsertPreservesUses(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("old wording").SetUses(42).SaveX(ctx)

	require.NoError(t, repo.Upsert(1001, spec("!hello", "new wording", false, 0)))
	repo.Close(ctx)

	row := client.Commands.Query().OnlyX(ctx)
	assert.Equal(t, "new wording", row.Response)
	assert.Equal(t, int64(42), row.Uses)
}

func TestUpsertEachIsolatesPoisonItem(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	client.Commands.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if name, _ := m.Field("name"); name == "bad" {
				_ = m.SetField("response", "")
			}
			return next.Mutate(ctx, m)
		})
	})

	require.NoError(t, repo.Upsert(1001, spec("!ok", "fine", false, 0)))
	require.Error(t, repo.Upsert(1001, spec("!bad", "fine", false, 0)))
	repo.Close(ctx)

	rows := client.Commands.Query().AllX(ctx)
	require.Len(t, rows, 1)
	assert.Equal(t, "ok", rows[0].Name)
	events := pub.On(data.SubjectCommandChanged)
	require.Len(t, events, 1)
	var dto data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(events[0].Payload, &dto))
	assert.Equal(t, "ok", dto.Name)
}

func TestRenameUpdatesRowInPlace(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	repo.Upsert(1001, spec("!old", "the response", false, 7))
	repo.Close(ctx)
	originalID := client.Commands.Query().FirstX(ctx).ID

	repo2 := repository.NewCommands(client, pub, nil, zap.NewNop())
	defer repo2.Close(ctx)

	baseline := len(pub.On(data.SubjectCommandChanged))

	require.NoError(t, repo2.Rename(ctx, 1001, "!old", spec("!new", "the response", true, 7)))

	rows := client.Commands.Query().AllX(ctx)
	require.Len(t, rows, 1)
	assert.Equal(t, "new", rows[0].Name)
	assert.Equal(t, originalID, rows[0].ID, "rename must preserve the row identity")
	assert.True(t, rows[0].StreamOnlineOnly)

	events := pub.On(data.SubjectCommandChanged)
	require.Len(t, events, baseline+1)
	var changed data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(events[baseline].Payload, &changed))
	assert.Equal(t, "old", changed.PreviousName)
	assert.Equal(t, originalID, changed.CommandID)
	assert.Equal(t, 2, changed.Revision)
	assert.False(t, changed.Deleted)
	assert.Equal(t, "new", changed.Name)
	assert.True(t, changed.StreamOnlineOnly)
}

func TestRenameDeletedRowDoesNotRecreate(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	require.NoError(t, repo.Upsert(1001, spec("ghost", "old", true, 0)))
	require.NoError(t, repo.Delete(ctx, 1001, "ghost"))
	require.ErrorIs(t, repo.Rename(ctx, 1001, "ghost", spec("new", "resp", true, 0)), repository.ErrCommandConflict)
	require.Empty(t, client.Commands.Query().AllX(ctx))
}

func TestListServedFromCache(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()

	client.Commands.Create().
		SetUserID(1001).
		SetName("!hello").
		SetResponse("hi").
		ExecX(ctx)

	views, err := repo.List(ctx, 1001)
	require.NoError(t, err)
	require.Len(t, views, 1)

	client.Commands.Update().SetResponse("changed").SaveX(ctx)

	views, err = repo.List(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, "hi", views[0].Response, "read must come from the in-process cache")

	repo.Invalidate(1001)

	views, err = repo.List(ctx, 1001)
	require.NoError(t, err)
	assert.Equal(t, "changed", views[0].Response)
}

func userCooldownSpec(name string) repository.CommandSpec {
	s := spec(name, "lurking", false, 5)
	s.UserCooldown = 60
	return s
}

func requireStoredCooldowns(t *testing.T, client *ent.Client, pub *bustest.Publisher, name string) {
	t.Helper()
	row := client.Commands.Query().OnlyX(context.Background())
	require.Equal(t, name, row.Name)
	assert.Equal(t, [2]uint{5, 60}, [2]uint{row.Cooldown, row.UserCooldown})

	events := pub.On(data.SubjectCommandChanged)
	var dto data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(events[len(events)-1].Payload, &dto))
	assert.Equal(t, [2]uint{5, 60}, [2]uint{dto.Cooldown, dto.UserCooldown}, "projection event for %s", name)
}

func TestUserCooldownSurvivesEveryWritePath(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	require.NoError(t, repo.Upsert(1001, userCooldownSpec("!lurk")))
	repo.Close(ctx)
	requireStoredCooldowns(t, client, pub, "lurk")

	repo = repository.NewCommands(client, pub, nil, zap.NewNop())
	defer repo.Close(ctx)
	views, err := repo.List(ctx, 1001)
	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, uint(60), views[0].UserCooldown)

	require.NoError(t, repo.Rename(ctx, 1001, "!lurk", userCooldownSpec("!afk")))
	requireStoredCooldowns(t, client, pub, "afk")

	require.NoError(t, repo.Delete(ctx, 1001, "!afk"))
	restored, err := repo.Restore(ctx, 1001, userCooldownSpec("!afk"), 12)
	require.NoError(t, err)
	require.True(t, restored)
	requireStoredCooldowns(t, client, pub, "afk")
}

func TestDeleteAllForUserKeepsCommandsAReregisteredAccountCreated(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	cutoff := time.Now()
	for _, row := range []struct {
		user    uint64
		name    string
		created time.Time
	}{
		{1001, "old", cutoff.Add(-time.Hour)},
		{1001, "new", cutoff.Add(time.Hour)},
		{2002, "other", cutoff.Add(-time.Hour)},
	} {
		client.Commands.Create().SetUserID(row.user).SetName(row.name).SetResponse("hi").SetCreatedAt(row.created).SaveX(ctx)
	}

	require.NoError(t, repo.DeleteAllForUser(ctx, 1001, cutoff))

	var names []string
	for _, row := range client.Commands.Query().Order(ent.Asc("name")).AllX(ctx) {
		names = append(names, row.Name)
	}
	assert.Equal(t, []string{"new", "other"}, names)
}

func TestSetActiveOnMissingRowSkipsReadback(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	defer repo.Close(ctx)
	client.Commands.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			t.Error("missing command should not be read back")
			return next.Query(ctx, q)
		})
	}))
	view, err := repo.SetActive(ctx, 1001, repository.CommandTarget{Name: "missing"}, false)
	require.NoError(t, err)
	require.Nil(t, view)
	require.Empty(t, pub.On(data.SubjectCommandChanged))
}
