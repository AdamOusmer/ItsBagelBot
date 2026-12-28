// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"go.uber.org/zap"
)

type skipRead struct{}

const guardedSkipCalls = 5

func followupRead(ctx context.Context) context.Context {
	if ctx.Value(backgroundRead{}) == nil {
		return ctx
	}
	return context.WithValue(ctx, backgroundRead{}, guardedSkipCalls)
}

func (p *api) ReadQueue(ctx context.Context, req gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error) {
	if req.Progress && ctx.Value(skipRead{}) == nil {
		ctx = context.WithValue(ctx, backgroundRead{}, guardedSkipCalls+1)
	}
	return p.playerQueue(ctx, req), nil
}

func (p *api) Submit(ctx context.Context, req gossiprpc.Request) (gossiprpc.SpotifyPlayerReply, error) {
	return p.queueTrack(ctx, req), nil
}

func (p *api) sharedPlayback(ctx context.Context, req gossiprpc.Request, fetch songqueue.QueueRefresh) (gossiprpc.SpotifyQueueReply, error) {
	if ctx.Value(skipRead{}) != nil || req.TrackID != "" {
		return fetch(ctx, req)
	}
	result, shared, err := p.cache.Share(ctx, core.Key(providerName, "playback", fmt.Sprintf("%s|%t", req.ChannelID, req.Progress)), func(work context.Context) (any, error) {
		return fetch(work, req)
	})
	if err != nil {
		return gossiprpc.SpotifyQueueReply{}, err
	}
	reply := result.(gossiprpc.SpotifyQueueReply)
	if shared {
		return reply.Clone(), nil
	}
	return reply, nil
}

func (p *api) observedQueue(ctx context.Context, req gossiprpc.Request) any {
	if p.songs == nil {
		return p.playerQueue(ctx, req)
	}
	reply, err := p.songs.Refresh(ctx, req)
	if err != nil {
		return gossiprpc.SpotifyQueueReply{Error: "song queue unavailable"}
	}
	return reply
}

func (p *api) skip(ctx context.Context, req gossiprpc.Request) any {
	id, valid := gossiprpc.ParseSongChannel(req.ChannelID)
	if !valid {
		return gossiprpc.SpotifyPlayerReply{Error: "invalid channel"}
	}
	if err := p.held(ctx, req.ChannelID); err != nil {
		return p.playerFailed(err)
	}
	if p.songs == nil {
		return gossiprpc.SpotifyPlayerReply{Error: "song queue unavailable"}
	}
	req = gossiprpc.Request{ChannelID: req.ChannelID, Progress: true}
	reply, err := songqueue.Skip(ctx, p.songs.Valkey, req.ChannelID, p.skipPlayer(req))
	if err != nil {
		return p.skipFailed(ctx, id, err)
	}
	if reply.Code != gossiprpc.SpotifyCodeThrottled {
		p.wakeAfterSkip(ctx, id)
	}
	return reply
}

func (p *api) skipFailed(ctx context.Context, id uint64, err error) gossiprpc.SpotifyPlayerReply {
	var hold songqueue.PlaybackHold
	if errors.As(err, &hold) {
		return gossiprpc.SpotifyPlayerReply{Error: hold.Error(), Code: gossiprpc.SpotifyCodeThrottled, RetryAfterMS: int64(hold)}
	}
	if errors.Is(err, valkey.ErrSongPlaybackChanged) {
		p.wakeAfterSkip(ctx, id)
		return gossiprpc.SpotifyPlayerReply{Error: "playback changed", Code: "queue_changed"}
	}
	return gossiprpc.SpotifyPlayerReply{Error: "Spotify playback unavailable"}
}

func (p *api) skipPlayer(req gossiprpc.Request) songqueue.Player {
	return songqueue.Player{
		Read: func(ctx context.Context) *gossiprpc.SpotifyQueueReply {
			q, err := p.songs.Refresh(context.WithValue(ctx, skipRead{}, true), req)
			if err != nil {
				return nil
			}
			return &q
		},
		Next: func(ctx context.Context) (gossiprpc.SpotifyPlayerReply, error) { return p.next(ctx, req), nil },
	}
}

func (p *api) wakeAfterSkip(ctx context.Context, id uint64) {
	wake, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := p.songs.Wake(wake, id); err != nil {
		p.log.Warn("song watch wake failed", zap.Error(err))
	}
}

func (p *api) syncPlaying(ctx context.Context, channel, track string) {
	id, valid := gossiprpc.ParseSongChannel(channel)
	if !valid {
		return
	}
	if _, err := p.songs.Songs.SyncPlaying(ctx, id, track); err != nil {
		p.log.Warn("song sync failed", zap.Error(err))
	}
}

func (p *api) legacyQueue(ctx context.Context, req gossiprpc.Request) any {
	if _, valid := gossiprpc.ParseSongChannel(req.ChannelID); !valid {
		return gossiprpc.SpotifyPlayerReply{Error: "invalid channel"}
	}
	ok, err := valkey.HasLegacySong(ctx, p.songs.Valkey, req.ChannelID, req.TrackID)
	if err != nil || !ok {
		return gossiprpc.SpotifyPlayerReply{Error: "song request unavailable"}
	}
	return p.queueTrack(ctx, req)
}
