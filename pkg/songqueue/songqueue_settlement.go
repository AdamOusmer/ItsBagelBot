// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"errors"
	"slices"
	"time"

	"ItsBagelBot/pkg/valkey"
)

func (o *SpotifyQueueObserver) settle(ctx context.Context, channel uint64, q SongQueueSnapshot) error {
	for _, payment := range q.Settlements {
		if err := o.Resolve(ctx, channel, payment); err != nil {
			return err
		}
		if err := o.Songs.ackSong(ctx, channel, payment.RedemptionID); err != nil {
			return err
		}
	}
	return nil
}

func (s *ValkeySongQueueStore) ackSong(ctx context.Context, channel uint64, id string) error {
	return s.mutate(ctx, channel, nil, func(d *songQueueDoc) error {
		d.Settlements = slices.DeleteFunc(d.Settlements, func(item valkey.SongSettlement) bool { return item.RedemptionID == id })
		return nil
	})
}

func (o *SpotifyQueueObserver) activeRequests(ctx context.Context, channel uint64, q SongQueueSnapshot) (SongQueueSnapshot, error) {
	policy, err := o.Policy(ctx, channel, true)
	if err != nil {
		return q, err
	}
	if policy.Enabled && policy.Live {
		return q, nil
	}
	return o.pruneQueue(ctx, channel, policy)
}

func (o *SpotifyQueueObserver) pruneQueue(ctx context.Context, channel uint64, policy ChannelReply) (SongQueueSnapshot, error) {
	if err := o.Songs.expireSongs(ctx, channel, policy.Live, policy.Enabled); err != nil {
		return SongQueueSnapshot{}, err
	}
	return o.Songs.Snapshot(ctx, channel, 1)
}

func (q SongQueueSnapshot) expired() bool {
	if expiredRequest(q.WaitingSince) {
		return true
	}
	return q.Sent > 0 && expiredSubmission(q.UpNext[0])
}

func expiredSubmission(e SongEntry) bool {
	at := e.SentAt
	if at == 0 {
		at = e.EnqueuedAt
	}
	now := time.Now().UnixMilli()
	if at <= 0 || now-at < time.Hour.Milliseconds() {
		return false
	}
	return !e.InFlight || e.NeedsReview(now)
}

func expireSubmissions(d *songQueueDoc, replay string) {
	d.Up = slices.DeleteFunc(d.Up, func(entry SongEntry) bool {
		if replay != "" && entry.RequestID == replay {
			return false
		}
		if !expiredSubmission(entry) {
			return false
		}
		d.Settle(&entry, false)
		return true
	})
}

func expiredRequest(at int64) bool {
	return at > 0 && time.Since(time.UnixMilli(at)) >= 24*time.Hour
}

func (s *ValkeySongQueueStore) expireSongs(ctx context.Context, channel uint64, live, enabled bool) error {
	return s.mutate(ctx, channel, nil, func(d *songQueueDoc) error {
		expireSubmissions(d, "")
		d.Waiting = slices.DeleteFunc(d.Waiting, func(entry SongEntry) bool {
			offline := entry.OnlineOnly && !live
			if enabled && keepRequest(entry, offline) {
				return false
			}
			d.Settle(&entry, false)
			return true
		})
		return nil
	})
}

func (o *SpotifyQueueObserver) validateHead(ctx context.Context, channel uint64, entry SongEntry) error {
	policy, err := o.Policy(ctx, channel, entry.OnlineOnly)
	if err != nil {
		return err
	}
	if !policy.Enabled {
		return errors.New("song requests unavailable")
	}
	if entry.OnlineOnly && !policy.Live {
		return errors.Join(errors.New("stream ended"), o.Songs.expireSongs(ctx, channel, false, true))
	}
	return nil
}

func keepRequest(e SongEntry, offline bool) bool { return !offline && !expiredRequest(e.EnqueuedAt) }
