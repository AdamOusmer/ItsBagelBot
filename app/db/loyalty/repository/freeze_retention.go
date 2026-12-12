// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"time"

	"ItsBagelBot/app/db/loyalty/ent/freezebalance"
	"ItsBagelBot/app/db/loyalty/ent/snapshot"
)

const freezePruneGrace = 2 * time.Minute

func (r *Loyalty) PruneFreezeSnapshots(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, watchHistoryPruneBudget)
	defer cancel()
	snapshots, err := r.expiredSnapshots(ctx)
	if err != nil {
		return err
	}
	for i := 0; i < len(snapshots) && ctx.Err() == nil; i++ {
		if err := r.pruneSnapshot(ctx, snapshots[i]); err != nil {
			return err
		}
	}
	return nil
}

func (r *Loyalty) expiredSnapshots(ctx context.Context) ([]snapshotKey, error) {
	now := time.Now()
	rows, err := r.client.Snapshot.Query().Where(snapshot.ExpiresAtMsLT(now.UnixMilli()), snapshot.Or(snapshot.OwnerNotNil(), snapshot.ExpiresAtMsLT(now.Add(-freezePruneGrace).UnixMilli()))).Order(snapshot.ByExpiresAtMs()).Limit(16).All(ctx)
	keys := make([]snapshotKey, len(rows))
	for i, row := range rows {
		keys[i] = snapshotKey{row.ID, SnapshotID(row.SnapshotID)}
	}
	return keys, err
}

func (r *Loyalty) pruneSnapshot(ctx context.Context, key snapshotKey) error {
	if err := r.client.Snapshot.Update().Where(key.match()).SetPruning(1).Exec(ctx); err != nil {
		return err
	}
	for ctx.Err() == nil {
		rows, err := r.client.FreezeBalance.Query().Where(key.balances()).Order(freezebalance.ByViewerID()).Limit(watchHistoryPruneBatch).Select(freezebalance.FieldViewerID).All(ctx)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			_, err = r.client.Snapshot.Delete().Where(key.match()).Exec(ctx)
			return err
		}
		last := rows[len(rows)-1].ViewerID
		_, err = r.client.FreezeBalance.Delete().Where(key.balances(), freezebalance.ViewerIDLTE(last)).Exec(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}
