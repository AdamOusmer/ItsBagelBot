// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/songwatch"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

var spotifyPlayerQueue = GossipRoute{Provider: "spotify", Endpoint: "playerqueue"}

type SongWatcher interface {
	Wake(ctx context.Context, channel uint64) error
}

func PlayerQueueIDsOf(reply gossiprpc.SpotifyQueueReply) PlayerQueueIDs {
	ids := PlayerQueueIDs{UpcomingIDs: make([]string, 0, len(reply.UpNext))}
	for _, entry := range reply.UpNext {
		ids.UpcomingIDs = append(ids.UpcomingIDs, entry.ID)
	}
	if reply.Current != nil {
		ids.CurrentID = reply.Current.ID
	}
	return ids
}

type SpotifyQueueObserver struct {
	Gossip GossipCaller
	Songs  SongQueueStore
	Live   IsLiveChecker

	seen sync.Map
}

func (o *SpotifyQueueObserver) Observe(ctx context.Context, channel uint64) (songwatch.Observation, error) {
	live, err := o.Live.IsLive(ctx, channel)
	if err != nil || !live {
		o.seen.Delete(channel)
		return songwatch.Observation{Stop: err == nil}, err
	}
	reply, err := o.read(ctx, channel)
	if err != nil {
		return songwatch.Observation{}, err
	}
	if reply.RetryAfterMS > 0 {
		return songwatch.Observation{Hold: time.Duration(reply.RetryAfterMS) * time.Millisecond}, nil
	}
	if reply.Error != "" {
		return songwatch.Observation{}, errors.New(reply.Error)
	}
	return songwatch.Observation{Remaining: trackRemaining(reply)}, o.record(ctx, channel, reply)
}

func (o *SpotifyQueueObserver) read(ctx context.Context, channel uint64) (gossiprpc.SpotifyQueueReply, error) {
	req := gossiprpc.Request{ChannelID: strconv.FormatUint(channel, 10), Progress: true}
	if known, ok := o.seen.Load(channel); ok {
		req.TrackID = known.(string)
	}
	var reply gossiprpc.SpotifyQueueReply
	err := o.Gossip.Call(ctx, spotifyPlayerQueue, req, &reply)
	return reply, err
}

func (o *SpotifyQueueObserver) record(ctx context.Context, channel uint64, reply gossiprpc.SpotifyQueueReply) error {
	if reply.Unchanged {
		return nil
	}
	ids := PlayerQueueIDsOf(reply)
	o.seen.Store(channel, ids.CurrentID)
	_, err := o.Songs.SyncQueue(ctx, channel, ids)
	return err
}

func trackRemaining(reply gossiprpc.SpotifyQueueReply) time.Duration {
	if !reply.Playing || reply.DurationMS <= reply.ProgressMS {
		return 0
	}
	return time.Duration(reply.DurationMS-reply.ProgressMS) * time.Millisecond
}
