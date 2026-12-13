// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"time"

	"ItsBagelBot/app/db/loyalty/ent"
	"ItsBagelBot/app/db/loyalty/ent/watchviewer"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/watchtime"
)

const (
	watchStatementBytes = 128 * 1024
	watchStatementRows  = 64
)

type watchViewer struct {
	entry   data.LoyaltyEarnEntry
	receipt string
}

type watchPosting struct {
	award    data.WatchAwardDTO
	postedAt time.Time
	hash     string
}

func watchViewers(a data.WatchAwardDTO) []watchViewer {
	entries := slices.Clone(a.Entries)
	slices.SortStableFunc(entries, func(a, b data.LoyaltyEarnEntry) int { return cmp.Compare(a.ViewerID, b.ViewerID) })
	entries = slices.CompactFunc(entries, func(a, b data.LoyaltyEarnEntry) bool { return a.ViewerID == b.ViewerID })
	prefix := fmt.Sprintf("%d:%d:%s:%s:", a.UserID, a.AccountCreatedAt, a.LiveSession, a.WindowID)
	viewers := make([]watchViewer, 0, len(entries))
	for _, entry := range entries {
		digest := sha256.Sum256([]byte(fmt.Sprint(prefix, entry.ViewerID)))
		viewers = append(viewers, watchViewer{entry: entry, receipt: hex.EncodeToString(digest[:])})
	}
	return viewers
}

func watchChunkSize(viewers []watchViewer) int {
	bytes := 4096
	for i, viewer := range viewers[:min(watchStatementRows, len(viewers))] {
		bytes += 192 + 2*(len(viewer.entry.ViewerLogin)+len(viewer.entry.ViewerName))
		if bytes > watchStatementBytes {
			return max(1, i)
		}
	}
	return min(watchStatementRows, len(viewers))
}

func (r *Loyalty) postWatchChunk(ctx context.Context, tx *ent.Tx, posting watchPosting, viewers []watchViewer) ([]watchViewer, error) {
	// Lock the account fence before the transaction's first plain read and hold it until commit or the plain receipt INSERT can race another award.
	admitted, err := newWatchViewers(ctx, tx, viewers)
	if err != nil || len(admitted) == 0 {
		return nil, err
	}
	err = tx.WatchViewer.MapCreateBulk(admitted, func(c *ent.WatchViewerCreate, i int) {
		c.SetID(admitted[i].receipt).SetUserID(posting.award.UserID).SetCreatedAt(posting.postedAt.Unix()).SetWindowStartedAtMs(watchtime.WindowStartUnixMilli(posting.award))
	}).Exec(ctx)
	if err != nil {
		return nil, err
	}
	window, ids := posting.earnings(admitted)
	return admitted, window.post(ctx, tx, ids, posting.postedAt)
}

func newWatchViewers(ctx context.Context, tx *ent.Tx, viewers []watchViewer) ([]watchViewer, error) {
	ids := make([]string, len(viewers))
	for i, v := range viewers {
		ids[i] = v.receipt
	}
	stored, err := tx.WatchViewer.Query().Where(watchviewer.IDIn(ids...)).IDs(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(stored))
	for _, id := range stored {
		seen[id] = true
	}
	return slices.DeleteFunc(slices.Clone(viewers), func(v watchViewer) bool { return seen[v.receipt] }), nil
}

func (p watchPosting) earnings(viewers []watchViewer) (earnedWindow, []uint64) {
	w := earnedWindow{user: p.award.UserID, sums: make(map[balKey]*earnSum, len(viewers))}
	ids := make([]uint64, len(viewers))
	for i, v := range viewers {
		e := v.entry
		ids[i] = e.ViewerID
		w.sums[balKey{w.user, e.ViewerID}] = &earnSum{points: e.Points, watchSeconds: e.WatchSeconds, login: e.ViewerLogin, name: e.ViewerName}
	}
	return w, ids
}
