// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"

	"ItsBagelBot/app/db/loyalty/ent"
)

func (r *Loyalty) preflightWatchBalances(ctx context.Context, tx *ent.Tx, posting watchPosting) error {
	viewers := watchViewers(posting.award)
	for len(viewers) > 0 {
		n := watchChunkSize(viewers)
		if err := r.preflightWatchChunk(ctx, tx, posting, viewers[:n]); err != nil {
			return err
		}
		viewers = viewers[n:]
	}
	return nil
}

func (r *Loyalty) preflightWatchChunk(ctx context.Context, tx *ent.Tx, posting watchPosting, viewers []watchViewer) error {
	admitted, err := newWatchViewers(ctx, tx, viewers)
	if err != nil || len(admitted) == 0 {
		return err
	}
	window, ids := posting.earnings(admitted)
	_, err = window.balances(ctx, tx, ids)
	return err
}
