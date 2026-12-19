// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"ItsBagelBot/pkg/codec"
	valkey_go "github.com/valkey-io/valkey-go"
)

var ErrSongPlaybackChanged = errors.New("playback changed during song request")

func PrepareSongSkip(ctx context.Context, client valkey_go.Client, id, first string) (SongQueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	doc := SongQueueDocument(id)
	raw, err := doc.Read(ctx, client)
	if err != nil || raw == "" {
		return SongQueueEntry{}, err
	}
	var queue SongQueueDoc
	if err := codec.Unmarshal([]byte(raw), &queue); err != nil {
		return SongQueueEntry{}, err
	}
	if queue.ChangingUntil > time.Now().UnixMilli() {
		return SongQueueEntry{}, ErrSongPlaybackChanged
	}
	legacy, err := legacySkip(ctx, client, id, first)
	if err != nil || legacy {
		return SongQueueEntry{TrackID: first}, err
	}
	return queue.prepare(ctx, client, id, raw)
}

func legacySkip(ctx context.Context, client valkey_go.Client, id, first string) (bool, error) {
	if first == "" {
		return false, nil
	}
	return HasLegacySong(ctx, client, id, first)
}

func (queue SongQueueDoc) prepare(ctx context.Context, client valkey_go.Client, id, raw string) (SongQueueEntry, error) {
	if len(queue.Up) > 0 {
		return queue.Up[0], queue.Up[0].canSkip()
	}
	if len(queue.Waiting) == 0 {
		return SongQueueEntry{}, nil
	}
	return queue.expedite(ctx, client, id, raw)
}

func (queue SongQueueDoc) expedite(ctx context.Context, client valkey_go.Client, id, raw string) (SongQueueEntry, error) {
	head := &queue.Waiting[0]
	if head.SkipUntil > time.Now().UnixMilli() {
		return SongQueueEntry{}, ErrSongPlaybackChanged
	}
	deadline, _ := ctx.Deadline()
	head.SkipUntil = deadline.UnixMilli()
	next, err := codec.MarshalToString(queue)
	if err != nil {
		return SongQueueEntry{}, err
	}
	doc := SongQueueDocument(id)
	signal := listenForSkip(ctx, client, head.skip().key(doc))
	change := SongQueueChange{Before: raw, After: next, Wake: true}
	if err := signal.request(ctx, client, doc, change); err != nil {
		return SongQueueEntry{}, err
	}
	return head.verifySkip(ctx, client, id)
}

func (s skipSignal) request(ctx context.Context, client valkey_go.Client, doc CASDocument, change SongQueueChange) error {
	if err := s.wait(ctx, s.ready); err != nil {
		return err
	}
	changed, err := doc.SwapSongs(ctx, client, change)
	if err != nil {
		return err
	}
	if !changed {
		return ErrSongPlaybackChanged
	}
	return s.wait(ctx, s.done)
}

func (e SongQueueEntry) canSkip() error {
	if e.Unverified || e.InFlight {
		return ErrSongPlaybackChanged
	}
	return nil
}

type SongSkip struct {
	request string
	until   int64
}

func (e SongQueueEntry) skip() SongSkip {
	return SongSkip{e.RequestID, e.SkipUntil}
}

func (s SongSkip) key(doc CASDocument) string {
	return doc.Key + ":skip:" + s.request + ":" + strconv.FormatInt(s.until, 10)
}

func (q SongQueueDoc) PendingSkip() SongSkip {
	if len(q.Up) > 0 && q.Up[0].InFlight {
		return q.Up[0].skip()
	}
	if len(q.Up) == 0 && len(q.Waiting) > 0 {
		return q.Waiting[0].skip()
	}
	return SongSkip{}
}

const songSkipChannel = "songwatch:v2:skip"

type skipSignal struct {
	ready, done chan struct{}
	stopped     chan error
}

func listenForSkip(ctx context.Context, client valkey_go.Client, key string) skipSignal {
	signal := skipSignal{make(chan struct{}), make(chan struct{}), make(chan error, 1)}
	ready := sync.OnceFunc(func() { close(signal.ready) })
	done := sync.OnceFunc(func() { close(signal.done) })
	ctx = valkey_go.WithOnSubscriptionHook(ctx, func(sub valkey_go.PubSubSubscription) {
		if sub.Kind == "subscribe" {
			ready()
		}
	})
	go func() {
		signal.stopped <- client.Receive(ctx, client.B().Subscribe().Channel(songSkipChannel).Build(), func(msg valkey_go.PubSubMessage) {
			if msg.Message == key {
				done()
			}
		})
	}()
	return signal
}

func (s skipSignal) wait(ctx context.Context, event <-chan struct{}) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-s.stopped:
		return errors.Join(ErrSongPlaybackChanged, err)
	case <-event:
		return ctx.Err()
	}
}

func (head SongQueueEntry) verifySkip(ctx context.Context, client valkey_go.Client, id string) (SongQueueEntry, error) {
	q, err := ReadSongQueueDoc(ctx, client, id)
	if err != nil {
		return SongQueueEntry{}, err
	}
	if len(q.Up) == 0 || head.skip() != q.Up[0].skip() {
		return SongQueueEntry{}, ErrSongPlaybackChanged
	}
	return q.Up[0], q.Up[0].canSkip()
}
