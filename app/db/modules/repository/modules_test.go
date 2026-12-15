// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"

	"ItsBagelBot/app/db/modules/ent"
	"ItsBagelBot/app/db/modules/ent/enttest"
	"ItsBagelBot/app/db/modules/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/internal/testdb"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.uber.org/zap"
)

func moduleClient(t *testing.T) *ent.Client {
	t.Helper()
	return testdb.Open(t, "modulesent", func(d, dsn string) *ent.Client { return enttest.Open(t, d, dsn) })
}

func openModules(t *testing.T, client *ent.Client, pub bus.Publisher) *repository.Modules {
	t.Helper()
	repo := repository.NewModules(client, pub, nil, zap.NewNop())
	t.Cleanup(func() { repo.Close(context.Background()) })
	return repo
}

func setup(t *testing.T) (*ent.Client, *bustest.Publisher, *repository.Modules) {
	t.Helper()
	client, pub := moduleClient(t), bustest.NewPublisher()
	return client, pub, openModules(t, client, pub)
}

func TestListServedFromCacheUntilInvalidated(t *testing.T) {
	client := moduleClient(t)
	h := bus.NewInvalidations(nil, "", nil)
	repo := openModules(t, client, h.Publisher(bustest.NewPublisher()))
	ctx := context.Background()

	client.Modules.Create().
		SetUserID(1001).
		SetName("welcome").
		SetIsEnabled(true).
		ExecX(ctx)

	views, err := repo.List(ctx, 1001)
	require.NoError(t, err)
	require.Len(t, views, 1)

	client.Modules.Update().SetIsEnabled(false).SaveX(ctx)

	views, err = repo.List(ctx, 1001)
	require.NoError(t, err)
	assert.True(t, views[0].IsEnabled, "read must come from the in-process cache")

	h.Publish(data.SubjectModuleChanged, 1001)

	views, err = repo.List(ctx, 1001)
	require.NoError(t, err)
	assert.False(t, views[0].IsEnabled, "invalidation must expose the new state")
}

func intptr(i int) *int { return &i }

func TestPatchCreatesAndMerges(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()

	res, err := repo.Patch(ctx, 2001, "triggers", true, map[string]codec.RawMessage{"a": codec.RawMessage(`"1"`)}, nil)
	require.NoError(t, err)
	assert.False(t, res.Conflict)
	assert.Equal(t, 1, res.Rev)

	res, err = repo.Patch(ctx, 2001, "triggers", true, map[string]codec.RawMessage{"b": codec.RawMessage(`"2"`)}, intptr(1))
	require.NoError(t, err)
	assert.Equal(t, 2, res.Rev)

	rows := client.Modules.Query().AllX(ctx)
	require.Len(t, rows, 1, "merge must not create a second row")
	var cfg map[string]codec.RawMessage
	require.NoError(t, codec.Unmarshal(rows[0].Configs, &cfg))
	assert.JSONEq(t, `"1"`, string(cfg["a"]), "existing key survives the merge")
	assert.JSONEq(t, `"2"`, string(cfg["b"]))
	assert.JSONEq(t, `2`, string(cfg["__rev"]), "revision mirrored into the blob")
	assert.Equal(t, 2, rows[0].Revision)

	assert.Len(t, pub.On(data.SubjectModuleChanged), 2, "each landed patch announces once")
}

func TestPatchRejectsStaleRevision(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()

	_, err := repo.Patch(ctx, 2001, "triggers", true, map[string]codec.RawMessage{"a": codec.RawMessage(`"1"`)}, nil)
	require.NoError(t, err)
	_, err = repo.Patch(ctx, 2001, "triggers", true, map[string]codec.RawMessage{"b": codec.RawMessage(`"2"`)}, intptr(1))
	require.NoError(t, err)

	res, err := repo.Patch(ctx, 2001, "triggers", true, map[string]codec.RawMessage{"c": codec.RawMessage(`"3"`)}, intptr(1))
	require.NoError(t, err)
	assert.True(t, res.Conflict)
	assert.Equal(t, 2, res.Rev)

	rows := client.Modules.Query().AllX(ctx)
	var cfg map[string]codec.RawMessage
	require.NoError(t, codec.Unmarshal(rows[0].Configs, &cfg))
	_, hasC := cfg["c"]
	assert.False(t, hasC, "a conflicting patch must not write")
	assert.Equal(t, 2, rows[0].Revision)
}

func TestPatchMissingRowNonZeroExpectedConflicts(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()

	res, err := repo.Patch(ctx, 2001, "triggers", true, map[string]codec.RawMessage{"a": codec.RawMessage(`"1"`)}, intptr(3))
	require.NoError(t, err)
	assert.True(t, res.Conflict)
	assert.Empty(t, client.Modules.Query().AllX(ctx))
}

func TestSetNowReturnsCommittedRevisionAndRefreshesCachedList(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	client.Modules.Create().SetUserID(1001).SetName("queue").SetIsEnabled(false).SetConfigs([]byte(`{"message":"old"}`)).SetRevision(7).ExecX(ctx)
	_, err := repo.List(ctx, 1001)
	require.NoError(t, err)
	views, err := repo.SetNow(ctx, repository.ModuleWrite{UserID: 1001, Name: "queue", Enabled: true, Configs: codec.RawMessage(`{"message":"new"}`)})
	require.NoError(t, err)
	require.Len(t, views, 1)
	require.True(t, views[0].IsEnabled)
	require.Equal(t, 8, views[0].Revision)
	row := client.Modules.Query().OnlyX(ctx)
	require.True(t, row.IsEnabled, "save acknowledgement must follow the SQL commit")
	require.Equal(t, row.Revision, views[0].Revision)
	require.JSONEq(t, string(row.Configs), string(views[0].Configs))
	var event data.ModuleChangedDTO
	events := pub.On(data.SubjectModuleChanged)
	require.Len(t, events, 1)
	require.NoError(t, codec.Unmarshal(events[0].Payload, &event))
	require.Equal(t, row.Revision, event.Revision)
	require.True(t, event.IsEnabled)
}

func TestSetNowReturnsServerOwnedLoyaltyMetadata(t *testing.T) {
	_, _, repo := setup(t)
	repo.SetAccountInstanceResolver(func(context.Context, uint64) (int64, error) { return 100, nil })
	views, err := repo.SetNow(t.Context(), repository.ModuleWrite{UserID: 1001, Name: "loyalty", Enabled: true, Configs: codec.RawMessage(`{"__account_created_at":999}`)})
	require.NoError(t, err)
	require.Len(t, views, 1)
	require.Equal(t, int64(100), views[0].AccountCreatedAt)
	require.Equal(t, 1, views[0].Revision)
	_, err = repo.SetNow(t.Context(), repository.ModuleWrite{UserID: 1001, Name: "invalid.module", Enabled: true, Configs: codec.RawMessage(`{}`)})
	require.Error(t, err)
}
