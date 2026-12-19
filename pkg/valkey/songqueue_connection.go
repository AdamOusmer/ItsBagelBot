// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"errors"
	"time"

	valkey_go "github.com/valkey-io/valkey-go"
)

func ChangeSongConnection(ctx context.Context, client valkey_go.Client, id string, change func(context.Context) error) error {
	doc := SongQueueDocument(id)
	doc.TTL = 48 * time.Hour
	until := time.Now().Add(30 * time.Second).UnixMilli()
	err := doc.beginChange(ctx, client, until)
	if err != nil {
		return err
	}
	work, stop := context.WithDeadline(ctx, time.UnixMilli(until).Add(-5*time.Second))
	err = change(work)
	stop()
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return errors.Join(err, doc.editSongs(finish, client, func(q *SongQueueDoc, edit *SongQueueChange) (bool, error) {
		if q.ChangingUntil != until {
			return false, ErrSongPlaybackChanged
		}
		q.ChangingUntil = 0
		if err == nil {
			q.detach()
			edit.detachLegacy = true
		}
		return true, nil
	}))
}

func (q *SongQueueDoc) detach() {
	for i := range q.Up {
		q.Settle(&q.Up[i], false)
	}
	q.CancelWaiting()
	q.Up = nil
	q.Current = nil
}

func (doc CASDocument) beginChange(ctx context.Context, client valkey_go.Client, until int64) error {
	return doc.editSongs(ctx, client, func(q *SongQueueDoc, _ *SongQueueChange) (bool, error) {
		now := time.Now().UnixMilli()
		if q.ChangingUntil > now {
			return false, ErrSongPlaybackChanged
		}
		for _, entry := range q.Up {
			if entry.InFlight && !entry.NeedsReview(now) {
				return false, ErrSongPlaybackChanged
			}
		}
		q.ChangingUntil = until
		return true, nil
	})
}
