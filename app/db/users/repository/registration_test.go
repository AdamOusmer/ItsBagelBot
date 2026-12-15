// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"sync/atomic"
	"testing"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/repository"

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
