// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"fmt"
	"math"
	"testing"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/ent/commands"
	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus/bustest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestCommandUseGroupsSQLite(t *testing.T) {
	testCommandUseGroups(t, sqliteCommands(t, 1), 1)
}

type useRequest struct {
	id    string
	name  string
	count int64
}

type useGroupFixture struct {
	client *ent.Client
	repos  []*repository.Commands
	pub    *bustest.Publisher
}

func newUseGroupFixture(t *testing.T, client *ent.Client, replicas int) useGroupFixture {
	t.Helper()
	pub := bustest.NewPublisher()
	f := useGroupFixture{client: client, pub: pub}
	for range replicas {
		r := repository.NewCommands(client, pub, nil, zap.NewNop())
		t.Cleanup(func() { r.Close(context.Background()) })
		f.repos = append(f.repos, r)
	}
	return f
}

func (f useGroupFixture) submit(t *testing.T, requests []useRequest) {
	t.Helper()
	batch := make([]repository.UseDelivery, len(requests))
	for i, request := range requests {
		batch[i] = legacyDelivery(uint64(i+2), request.id, request.name, request.count)
	}
	applyAcrossWriters(t, f.repos, batch)
}

func applyAcrossWriters(t *testing.T, repos []*repository.Commands, batch []repository.UseDelivery) {
	t.Helper()
	for _, repo := range repos {
		require.NoError(t, repo.ApplyUses(t.Context(), data.SubjectCommandUsed, batch))
	}
}

func testCommandUseGroups(t *testing.T, client *ent.Client, replicas int) {
	t.Helper()
	f := newUseGroupFixture(t, client, replicas)
	ctx := t.Context()
	client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("hi").SaveX(ctx)
	client.Commands.Create().SetUserID(1001).SetName("full").SetResponse("hi").SetUses(math.MaxInt64 - 1).SaveX(ctx)
	client.Commands.Create().SetUserID(1001).SetName("almost").SetResponse("hi").SetUses(math.MaxInt64 - 1).SaveX(ctx)
	requests := make([]useRequest, 256)
	for i := range requests {
		requests[i] = useRequest{id: fmt.Sprint("use-", i), name: "hello", count: 3}
	}
	f.submit(t, requests)
	f.submit(t, requests)
	assert.Equal(t, int64(768), f.total(t, "hello"))
	assert.Zero(t, client.CommandUseBatch.Query().CountX(ctx))
	f.checkPoison(t)
	f.checkDistinctKeys(t)
}

func (f useGroupFixture) checkDistinctKeys(t *testing.T) {
	t.Helper()
	builders := make([]*ent.CommandsCreate, 128)
	requests := make([]useRequest, len(builders))
	want := make(map[string]int64, len(builders))
	for i := range builders {
		name := fmt.Sprint("key", i)
		builders[i] = f.client.Commands.Create().SetUserID(1001).SetName(name).SetResponse("hi")
		requests[i] = useRequest{id: "distinct-" + name, name: name, count: int64(i + 1)}
		want[name] = int64(i + 1)
	}
	require.NoError(t, f.client.Commands.CreateBulk(builders...).Exec(t.Context()))
	batch := make([]repository.UseDelivery, len(requests))
	for i, r := range requests {
		batch[i] = legacyDelivery(uint64(500+i), r.id, r.name, r.count)
	}
	applyAcrossWriters(t, f.repos, batch)
	got := make(map[string]int64, len(builders))
	for _, row := range f.client.Commands.Query().Where(commands.NameHasPrefix("key")).AllX(t.Context()) {
		got[row.Name] = row.Uses
	}
	assert.Equal(t, want, got)
}

func (f useGroupFixture) total(t *testing.T, name string) int64 {
	t.Helper()
	return f.client.Commands.Query().Where(commands.UserIDEQ(1001), commands.NameEQ(name)).OnlyX(t.Context()).Uses
}

func (f useGroupFixture) checkPoison(t *testing.T) {
	t.Helper()
	batch := []repository.UseDelivery{
		legacyDelivery(300, "overflow", "full", 2),
		legacyDelivery(301, "bad", "hello", -1),
		legacyDelivery(302, "missing", "deleted", 4),
		legacyDelivery(303, "boundary", "almost", 1),
	}
	for i := range 32 {
		batch = append(batch, legacyDelivery(uint64(304+i), fmt.Sprint("healthy-", i), "hello", 1))
	}
	applyAcrossWriters(t, f.repos, batch)
	for _, tc := range []struct {
		name string
		want int64
	}{{"hello", 800}, {"full", math.MaxInt64 - 1}, {"almost", math.MaxInt64}} {
		assert.Equal(t, tc.want, f.total(t, tc.name))
	}
	f.client.Commands.Create().SetUserID(1001).SetName("deleted").SetResponse("new").SaveX(t.Context())
	applyAcrossWriters(t, f.repos, batch)
	assert.Zero(t, f.total(t, "deleted"))
	applyAcrossWriters(t, f.repos, []repository.UseDelivery{legacyDelivery(400, "last-unit", "full", 1)})
	require.EqualValues(t, math.MaxInt64, f.total(t, "full"))
	require.Zero(t, f.client.CommandUseBatch.Query().CountX(t.Context()))
}
