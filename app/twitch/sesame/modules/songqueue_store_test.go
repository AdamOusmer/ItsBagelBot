// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/songqueue"
)

type fakeSongQueue struct {
	current *engine.SongEntry
	up      []engine.SongEntry
}

func (f *fakeSongQueue) Add(_ context.Context, _ uint64, e engine.SongEntry, limits engine.SongQueueLimits) (int, error) {
	if err := limits.Check(engine.SongQueueSnapshot{Current: f.current, UpNext: f.up}, e.RequesterID); err != nil {
		return 0, err
	}
	e.EnqueuedAt = time.Now().UnixMilli()
	f.up = append(f.up, e)
	return len(f.up), nil
}

func (f *fakeSongQueue) RetractOwn(_ context.Context, _ uint64, requesterID string) (engine.SongEntry, bool, error) {
	for i := len(f.up) - 1; i >= 0; i-- {
		if f.up[i].RequesterID == requesterID {
			out := f.up[i]
			out.Position = i + 1
			f.up = append(f.up[:i], f.up[i+1:]...)
			return out, true, nil
		}
	}
	return engine.SongEntry{}, false, nil
}

func (f *fakeSongQueue) RemoveAt(_ context.Context, _ uint64, position int) (engine.SongEntry, bool, error) {
	if position < 1 || position > len(f.up) {
		return engine.SongEntry{}, false, nil
	}
	i := position - 1
	out := f.up[i]
	out.Position = i + 1
	f.up = append(f.up[:i], f.up[i+1:]...)
	return out, true, nil
}

func (f *fakeSongQueue) SyncPlaying(_ context.Context, _ uint64, trackID string) (bool, error) {
	if trackID == "" {
		return false, nil
	}
	if f.current != nil && f.current.TrackID == trackID {
		return false, nil
	}
	for i := range f.up {
		if f.up[i].TrackID == trackID {
			entry := f.up[i]
			f.current = &entry
			f.up = f.up[i+1:]
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeSongQueue) SyncQueue(ctx context.Context, id uint64, player songqueue.PlayerQueueIDs, depth int) (engine.SongQueueSnapshot, error) {
	f.syncQueueCurrent(ctx, id, player)
	if len(player.UpcomingIDs) > 0 {
		f.dropSkippedBefore(player)
	}
	return f.Snapshot(ctx, id, depth)
}

func (f *fakeSongQueue) syncQueueCurrent(ctx context.Context, id uint64, player songqueue.PlayerQueueIDs) bool {
	currentID := player.CurrentID
	if currentID == "" {
		return f.clearCurrent()
	}
	changed, _ := f.SyncPlaying(ctx, id, currentID)
	if changed {
		return true
	}
	if f.current != nil && f.current.TrackID != currentID {
		return f.clearCurrent()
	}
	return false
}

func (f *fakeSongQueue) clearCurrent() bool {
	if f.current == nil {
		return false
	}
	f.current = nil
	return true
}

func (f *fakeSongQueue) dropSkippedBefore(player songqueue.PlayerQueueIDs) bool {
	firstID := player.UpcomingIDs[0]
	for i, entry := range f.up {
		if entry.TrackID != firstID {
			continue
		}
		if i == 0 {
			return false
		}
		f.up = f.up[i:]
		return true
	}
	return false
}

func (f *fakeSongQueue) Clear(_ context.Context, _ uint64) error {
	f.up = nil
	return nil
}

func (f *fakeSongQueue) Snapshot(_ context.Context, _ uint64, upNext int) (engine.SongQueueSnapshot, error) {
	snap := engine.SongQueueSnapshot{Current: f.current}
	n := upNext
	if n < 0 || n > len(f.up) {
		n = len(f.up)
	}
	snap.UpNext = make([]engine.SongEntry, n)
	copy(snap.UpNext, f.up[:n])
	for i := range snap.UpNext {
		snap.UpNext[i].Position = i + 1
	}
	return snap, nil
}

type queueGossip struct {
	engine.GossipCaller
	store *fakeSongQueue
}

func (g queueGossip) Call(ctx context.Context, route engine.GossipRoute, req gossiprpc.Request, out any) error {
	if err := g.GossipCaller.Call(ctx, route, req, out); err != nil {
		return err
	}
	switch r := out.(type) {
	case *gossiprpc.SpotifyQueueReply:
		if r.Error == "" {
			_, _ = g.store.SyncQueue(ctx, 1, songqueue.PlayerQueueIDsOf(*r), 0)
		}
	case *gossiprpc.SpotifyNowPlayingReply:
		if r.Track != nil {
			_, _ = g.store.SyncPlaying(ctx, 1, r.Track.ID)
		}
	}
	return nil
}

type queueClient struct {
	engine.SongQueueStore
	g engine.GossipCaller
}

func (c queueClient) Add(ctx context.Context, id uint64, e engine.SongEntry, l engine.SongQueueLimits) (int, error) {
	var out gossiprpc.SpotifyQueueReply
	err := c.g.Call(ctx, engine.GossipRoute{Provider: "spotify", Endpoint: "playerqueue"}, gossiprpc.Request{ChannelID: strconv.FormatUint(id, 10), Progress: true}, &out)
	if err != nil {
		var refusal bus.RPCReplyError
		if errors.As(err, &refusal) {
			return 0, err
		}
		return 0, bus.RPCReplyError{Message: "could not reach Spotify"}
	}
	if out.Error != "" {
		return 0, bus.RPCReplyError{Message: out.Error}
	}
	if out.Current == nil {
		return 0, bus.RPCReplyError{Message: "no active Spotify device, start playing something first"}
	}
	return c.SongQueueStore.Add(ctx, id, e, l)
}

func (f *fakeSongQueue) ResolveAdmission(_ context.Context, key songqueue.AdmissionKey) (int, error) {
	for i, e := range f.up {
		if e.RequestID == key.RequestID {
			return i + 1, nil
		}
	}
	return 0, nil
}
