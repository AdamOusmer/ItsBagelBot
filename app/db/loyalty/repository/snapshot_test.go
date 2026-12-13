// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent/snapshot"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnapshotsExpireAndPruneIndependently(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	ctx := t.Context()
	award := watchAward(freezeChannel, freezeViewer, 100)
	require.NoError(t, r.ApplyWatchAward(ctx, award))
	private := takeSnapshot(t, r)
	public := setFreeze(t, r)
	err := raw.Snapshot.Update().Where(snapshot.IDEQ(freezeChannel), snapshot.SnapshotIDEQ(string(private.SnapshotID))).SetExpiresAtMs(time.Now().Add(-time.Second).UnixMilli()).Exec(ctx)
	require.NoError(t, err)
	_, _, err = r.SnapshotBalance(ctx, freezeChannel, freezeViewer, private.SnapshotID)
	require.ErrorIs(t, err, loyaltyrepo.ErrSnapshotGone)
	_, err = r.BalanceCountAtLeast(ctx, freezeChannel, private.SnapshotID, loyaltyrepo.BalanceMinimums{})
	require.ErrorIs(t, err, loyaltyrepo.ErrSnapshotGone)

	_, err = r.CreateSnapshot(ctx, loyaltyrepo.SnapshotRequest{UserID: freezeChannel, Owner: "round:abc", ExpiresAt: time.Now().Add(time.Hour)})
	require.ErrorIs(t, err, loyaltyrepo.ErrSnapshotGone)

	require.NoError(t, r.PruneFreezeSnapshots(ctx))
	for _, tc := range []struct {
		id   loyaltyrepo.SnapshotID
		rows int
	}{{private.SnapshotID, 0}, {public.SnapshotID, 1}} {
		count := frozenCount(t, raw, tc.id)
		assert.Equal(t, tc.rows, count)
	}
}
