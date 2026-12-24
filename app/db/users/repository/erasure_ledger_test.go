// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"ItsBagelBot/app/db/users/repository"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/delegation"
	"ItsBagelBot/app/db/users/ent/tokens"
	"ItsBagelBot/app/db/users/ent/user"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/cache"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/objectstore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeErasureStore struct {
	mu      sync.Mutex
	objects map[string]time.Time
	putErr  error
}

func newFakeErasureStore() *fakeErasureStore {
	return &fakeErasureStore{objects: map[string]time.Time{}}
}

func (s *fakeErasureStore) PutNew(_ context.Context, key string, _ []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.putErr != nil {
		return s.putErr
	}
	if _, ok := s.objects[key]; ok {
		return objectstore.ErrExists
	}
	s.objects[key] = time.Now()
	return nil
}

func (s *fakeErasureStore) List(_ context.Context, prefix string) ([]objectstore.Info, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []objectstore.Info
	for key, at := range s.objects {
		if strings.HasPrefix(key, prefix) {
			out = append(out, objectstore.Info{Key: key, LastModified: at})
		}
	}
	return out, nil
}

func (s *fakeErasureStore) keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.objects))
	for key := range s.objects {
		out = append(out, key)
	}
	return out
}

type fakeRevoker struct{ revoked []string }

func (f *fakeRevoker) Revoke(_ context.Context, token string) error {
	f.revoked = append(f.revoked, token)
	return nil
}

func TestDeleteRecordsErasureOutsideDatabaseAndRevokesTwitchTokens(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	store, revoker := newFakeErasureStore(), &fakeRevoker{}
	repo.SetErasureStore(store)
	repo.SetTokenRevoker(revoker)

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@example.com"}))
	require.NoError(t, repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1001, Type: tokens.TypeAccessToken, Platform: tokens.PlatformTwitch, AccessToken: []byte("broadcaster-tok"), RefreshToken: []byte("refresh")}))
	require.NoError(t, repo.UpsertToken(ctx, repository.TokenWrite{UserID: 1001, Type: tokens.TypeUserToken, Platform: tokens.PlatformTwitch, AccessToken: []byte("user-tok")}))
	createdAt := client.User.Query().Where(user.IDEQ(1001)).OnlyX(ctx).CreatedAt.UnixMicro()

	require.NoError(t, repo.Delete(ctx, 1001))

	wantKeys := []string{fmt.Sprintf("erasures/1001-%d", createdAt)}
	assert.Equal(t, wantKeys, store.keys())
	assert.ElementsMatch(t, []string{"broadcaster-tok", "user-tok"}, revoker.revoked)
	assert.Equal(t, [2]int{0, 1}, [2]int{client.User.Query().CountX(ctx), len(pub.On(data.SubjectUserDeleted))})
}

func TestDeleteKeepsAccountWhenErasureRecordFails(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	store := newFakeErasureStore()
	store.putErr = errors.New("r2 unavailable")
	repo.SetErasureStore(store)

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@example.com"}))

	require.Error(t, repo.Delete(ctx, 1001))
	assert.Equal(t, 1, client.User.Query().CountX(ctx), "no record outside the database, no deletion")
	assert.Empty(t, pub.On(data.SubjectUserDeleted))

	store.putErr = nil
	require.NoError(t, repo.Delete(ctx, 1001))
	assert.Equal(t, 0, client.User.Query().CountX(ctx))
}

func TestDeleteKeepsAccountWhenHelperRemovalFails(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@example.com"}))
	failure := errors.New("helper removal failed")
	client.Delegation.Use(func(ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(context.Context, ent.Mutation) (ent.Value, error) { return nil, failure })
	})

	require.ErrorIs(t, repo.Delete(ctx, 1001), failure)

	assert.Equal(t, [3]int{1, 0, 0}, [3]int{client.User.Query().CountX(ctx), client.LifecycleErasure.Query().CountX(ctx), len(pub.On(data.SubjectUserDeleted))})
}

func TestReplayErasuresDeletesOnlyRestoredIncarnations(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	store := newFakeErasureStore()
	repo.SetErasureStore(store)

	restored := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	client.User.Create().SetID(1001).SetUsername("restored").SetEmail("a@example.com").SetCreatedAt(restored).SaveX(ctx)
	client.User.Create().SetID(1002).SetUsername("reregistered").SetEmail("b@example.com").SetCreatedAt(restored.Add(time.Hour)).SaveX(ctx)
	client.User.Create().SetID(1003).SetUsername("untouched").SetEmail("c@example.com").SetCreatedAt(restored).SaveX(ctx)
	for _, owner := range []uint64{1001, 1002} {
		require.NoError(t, repo.CreateDelegation(ctx, repository.DelegationLink{Token: fmt.Sprintf("invite-%d", owner), OwnerID: owner, OwnerLogin: "owner", Sections: []string{"commands"}}))
	}
	long := time.Now().Add(-2 * time.Hour)
	store.objects[fmt.Sprintf("erasures/1001-%d", restored.UnixMicro())] = long
	store.objects[fmt.Sprintf("erasures/1002-%d", restored.UnixMicro())] = long
	var refreshedLogins []string
	repo.Invalidations().Watch(invalidate.ScopeRename, func(e cache.Event) { refreshedLogins = append(refreshedLogins, e.Keys...) })

	erased, err := repo.ReplayErasures(ctx, time.Now())

	require.NoError(t, err)
	assert.Equal(t, 1, erased)
	remaining := client.User.Query().Order(ent.Asc(user.FieldID)).IDsX(ctx)
	assert.Equal(t, []uint64{1002, 1003}, remaining, "restored accounts are erased and newer incarnations survive")
	assert.Equal(t, []string{"restored"}, refreshedLogins, "only the erased account's public pages refresh")
	ownerLinks := func(id uint64) int {
		return client.Delegation.Query().Where(delegation.OwnerIDEQ(id)).CountX(ctx)
	}
	assert.Equal(t, [2]int{0, 1}, [2]int{ownerLinks(1001), ownerLinks(1002)}, "a newer incarnation keeps its own links")
	var deleted data.UserDeletedDTO
	require.Len(t, pub.On(data.SubjectUserDeleted), 1)
	require.NoError(t, codec.Unmarshal(pub.On(data.SubjectUserDeleted)[0].Payload, &deleted))
	assert.Equal(t, []any{uint64(1001), restored.UnixMicro(), false}, []any{deleted.UserID, deleted.AccountCreatedAt, deleted.DeletedAt.IsZero()})

	again, err := repo.ReplayErasures(ctx, time.Now())
	require.NoError(t, err)
	assert.Zero(t, again)
}

func TestReplayErasuresWaitsForInFlightDeletes(t *testing.T) {
	client, _, repo := setup(t)
	ctx := context.Background()
	store := newFakeErasureStore()
	repo.SetErasureStore(store)

	created := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	client.User.Create().SetID(1001).SetUsername("deleting").SetEmail("a@example.com").SetCreatedAt(created).SaveX(ctx)
	store.objects[fmt.Sprintf("erasures/1001-%d", created.UnixMicro())] = time.Now()

	erased, err := repo.ReplayErasures(ctx, time.Now())

	require.NoError(t, err)
	assert.Zero(t, erased)
	assert.True(t, client.User.Query().Where(user.IDEQ(1001)).ExistX(ctx))
}

func TestReplayErasuresResendsWithCommittedDeletionTime(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	store := newFakeErasureStore()
	repo.SetErasureStore(store)

	require.NoError(t, repo.Register(ctx, repository.Registration{ID: 1001, Username: "Mavey", DisplayName: "Mavey", Email: "mavey@example.com"}))
	require.NoError(t, repo.Delete(ctx, 1001))
	committed := client.LifecycleErasure.Query().OnlyX(ctx).DeletedAt
	client.LifecycleErasure.Update().ClearDeletedPublishedAt().ExecX(ctx)
	for key := range store.objects {
		store.objects[key] = committed.Add(-2 * time.Minute)
	}

	_, err := repo.ReplayErasures(ctx, time.Now())

	require.NoError(t, err)
	events := pub.On(data.SubjectUserDeleted)
	require.Len(t, events, 2)
	var resent data.UserDeletedDTO
	require.NoError(t, codec.Unmarshal(events[1].Payload, &resent))
	assert.True(t, resent.DeletedAt.Equal(committed), "a revoke-delayed commit must not shrink the consumers' cutoff")
}

func TestReplayErasuresRepeatsDeletionEventsForADay(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := context.Background()
	store := newFakeErasureStore()
	repo.SetErasureStore(store)

	now := time.Now().UTC()
	client.User.Create().SetID(1006).SetUsername("reregistered").SetEmail("a@example.com").SetCreatedAt(now).SaveX(ctx)
	deletedAt := make(map[uint64]time.Time)
	for _, row := range []struct {
		id        uint64
		age       time.Duration
		marker    bool
		done      bool
		published bool
	}{
		{1001, 30 * time.Minute, true, false, false},
		{1002, 10 * 24 * time.Hour, true, true, false},
		{1003, 23 * time.Hour, true, true, true},
		{1004, 25 * time.Hour, true, false, true},
		{1005, 30 * time.Minute, false, false, false},
		{1006, 30 * time.Minute, true, true, true},
	} {
		at := now.Add(-row.age)
		deletedAt[row.id] = at
		store.objects[fmt.Sprintf("erasures/%d-111", row.id)] = at
		if !row.marker {
			continue
		}
		q := client.LifecycleErasure.Create().SetUserID(row.id).SetAccountCreatedAt(111).SetDeletedAt(at)
		if row.done {
			q.SetCompletedAt(at)
		}
		if row.published {
			q.SetDeletedPublishedAt(at)
		}
		q.SaveX(ctx)
	}

	erased, err := repo.ReplayErasures(ctx, time.Now())

	require.NoError(t, err)
	assert.Zero(t, erased)
	events := pub.On(data.SubjectUserDeleted)
	require.Len(t, events, 3)
	for i, event := range events {
		var resent data.UserDeletedDTO
		require.NoError(t, codec.Unmarshal(event.Payload, &resent))
		assert.Equal(t, uint64(1001+i), resent.UserID)
		assert.True(t, resent.DeletedAt.Equal(deletedAt[resent.UserID]))
	}
}
