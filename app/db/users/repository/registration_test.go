// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/repository"
	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/pkg/cache"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReturningRegistrationPublishesPersistedState(t *testing.T) {
	client, pub, repo := setup(t)
	ctx := t.Context()
	reg := repository.Registration{ID: 1001, Username: "viewer", DisplayName: "Viewer", Email: "viewer@example.com"}
	require.NoError(t, repo.Register(ctx, reg))
	client.User.UpdateOneID(reg.ID).SetCommandsPageHidden(true).
		SetLeaderboardPageHidden(true).SetSongqueuePageHidden(true).SetAlpha(true).SetCreatorCode("bagel").SaveX(ctx)

	var reads atomic.Int64
	client.User.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, query ent.Query) (ent.Value, error) {
			reads.Add(1)
			return next.Query(ctx, query)
		})
	}))
	for i, login := range []string{"viewer", "renamed"} {
		reg.Username = login
		reads.Store(0)
		require.NoError(t, repo.Register(ctx, reg))
		assert.Equal(t, int64(1), reads.Load(), "registration should not re-query the user for publication")

		msgs := decodeChanged(t, pub)
		require.Len(t, msgs, i+2)
		dto := msgs[i+1]

		row := client.User.GetX(ctx, reg.ID)
		assert.Equal(t, login, dto.Username)
		assert.Equal(t, row.CreatedAt.UnixMicro(), dto.AccountCreatedAt)
		assert.Equal(t, row.StateRevision, dto.StateRevision)

		assert.Equal(t, []bool{true, true, true, true}, []bool{dto.CommandsPageHidden, dto.LeaderboardPageHidden, dto.SongQueuePageHidden, dto.Alpha})
		assert.Equal(t, "bagel", dto.CreatorCode)
	}
	require.NoError(t, repo.Reproject(ctx))
	events := decodeChanged(t, pub)
	require.Len(t, events, 4)
	require.Equal(t, events[2], events[3])
}

func missNextUserLookup(client *ent.Client) {
	missed := false
	client.User.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, query ent.Query) (ent.Value, error) {
			if missed {
				return next.Query(ctx, query)
			}
			missed = true
			return nil, &ent.NotFoundError{}
		})
	}))
}

func TestOnlyANewAccountClearsStoredHelpers(t *testing.T) {
	client, _, repo := setup(t)
	ctx := t.Context()
	reg := repository.Registration{ID: 1001, Username: "owner", DisplayName: "Owner", Email: "owner@example.com"}
	invite := func(token string) *ent.DelegationCreate {
		return client.Delegation.Create().SetToken(token).SetOwnerID(reg.ID).SetOwnerLogin("owner").SetSections([]string{"commands"})
	}
	invite("granted").SetDelegateID(2002).SetDelegateLogin("helper").SetConsumedAt(time.Now()).SaveX(ctx)
	invite("open").SaveX(ctx)
	invite("held").SetOwnerID(4004).SetDelegateID(reg.ID).SetDelegateLogin("owner").SetConsumedAt(time.Now()).SaveX(ctx)
	var refreshed []uint64
	repo.Invalidations().Watch(invalidate.ScopeDelegation, func(e cache.Event) { refreshed = append(refreshed, e.ID) })

	require.NoError(t, repo.Register(ctx, reg))

	assert.ElementsMatch(t, []uint64{1001, 2002, 4004}, refreshed)
	for _, delegateID := range []uint64{2002, reg.ID} {
		access, err := repo.ListAccessByDelegate(ctx, delegateID)
		require.NoError(t, err)
		assert.Empty(t, access, "a new account starts without helpers and helps nobody")
	}
	_, err := repo.ConsumeDelegation(ctx, "open", 3003, "late")
	assert.Error(t, err, "a new account starts without open invites")

	invite("fresh").SaveX(ctx)
	_, err = repo.ConsumeDelegation(ctx, "fresh", 2002, "helper")
	require.NoError(t, err)
	require.NoError(t, repo.Register(ctx, reg), "returning sign-in")
	missNextUserLookup(client)
	require.NoError(t, repo.Register(ctx, reg), "sign-in that races the first one")

	access, err := repo.ListAccessByDelegate(ctx, 2002)
	require.NoError(t, err)
	require.Len(t, access, 1)
	assert.Equal(t, "fresh", access[0].Token, "an existing account keeps its helpers")
}
