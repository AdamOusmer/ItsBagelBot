// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"errors"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/valkey"

	"github.com/google/uuid"
	vk "github.com/valkey-io/valkey-go"
)

type Player struct {
	Read func(context.Context) *gossiprpc.SpotifyQueueReply
	Next func(context.Context) (gossiprpc.SpotifyPlayerReply, error)
}

func Skip(ctx context.Context, client vk.Client, id string, player Player) (gossiprpc.SpotifyPlayerReply, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	key := "songwatch:v2:next:" + id
	lock := valkey.NewOwnerLock(client, key, uuid.NewString())
	if err := claimResult(lock.Acquire(ctx, 20*time.Second)); err != nil {
		return gossiprpc.SpotifyPlayerReply{}, err
	}
	defer release(ctx, lock)
	before, err := player.snapshot(ctx)
	if err != nil {
		return gossiprpc.SpotifyPlayerReply{}, err
	}
	if before.Current == nil || before.Current.ID == "" {
		return gossiprpc.SpotifyPlayerReply{Error: gossiprpc.RefusalSpotifyNoDevice, Code: gossiprpc.SpotifyCodeNoDevice}, nil
	}
	target, err := valkey.PrepareSongSkip(ctx, client, id, firstID(before))
	if err != nil {
		return gossiprpc.SpotifyPlayerReply{}, err
	}
	return player.advance(ctx, client, key, check{before: before, target: target})
}

func release(ctx context.Context, lock valkey.OwnerLock) {
	end, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	_ = lock.Release(end)
}

type check struct {
	before *gossiprpc.SpotifyQueueReply
	target valkey.SongQueueEntry
}

func claimResult(won bool, err error) error {
	if err != nil {
		return err
	}
	if !won {
		return valkey.ErrSongPlaybackChanged
	}
	return nil
}

type PlaybackHold int64

func (PlaybackHold) Error() string { return "Spotify playback throttled" }

func (p Player) snapshot(ctx context.Context) (*gossiprpc.SpotifyQueueReply, error) {
	q := p.Read(ctx)
	if q != nil && q.RetryAfterMS > 0 {
		return nil, PlaybackHold(q.RetryAfterMS)
	}
	if q == nil || q.Error != "" {
		return nil, errors.New("Spotify playback unavailable")
	}
	if q.Unchanged {
		return nil, valkey.ErrSongPlaybackChanged
	}
	if q.Current != nil && q.DurationMS <= 0 {
		return nil, errors.New("Spotify playback timing unavailable")
	}
	return q, nil
}

func (c check) samePlayback(q *gossiprpc.SpotifyQueueReply) bool {
	if q.Current == nil || q.Current.ID != c.before.Current.ID {
		return false
	}
	if q.ProgressMS < c.before.ProgressMS || q.Playing != c.before.Playing {
		return false
	}
	if c.target.TrackID == q.Current.ID && !c.target.Repeat {
		return false
	}
	return !ending(q)
}

func (c check) ready(q *gossiprpc.SpotifyQueueReply) bool {
	if c.target.TrackID == "" {
		return firstID(q) == firstID(c.before)
	}
	return firstID(q) == c.target.TrackID
}

func firstID(q *gossiprpc.SpotifyQueueReply) string {
	if len(q.UpNext) == 0 {
		return ""
	}
	return q.UpNext[0].ID
}

func (p Player) confirm(ctx context.Context, c check) error {
	ready, err := p.stillReady(ctx, c)
	if ready || err != nil {
		return err
	}
	if err := utils.Sleep(ctx, 750*time.Millisecond); err != nil {
		return err
	}
	ready, err = p.stillReady(ctx, c)
	if ready || err != nil {
		return err
	}
	return valkey.ErrSongPlaybackChanged
}

func (p Player) stillReady(ctx context.Context, c check) (bool, error) {
	q, err := p.snapshot(ctx)
	if err != nil {
		return false, err
	}
	if !c.samePlayback(q) {
		return false, valkey.ErrSongPlaybackChanged
	}
	return c.ready(q), nil
}

func (p Player) advance(ctx context.Context, client vk.Client, key string, c check) (gossiprpc.SpotifyPlayerReply, error) {
	if err := p.confirm(ctx, c); err != nil {
		return gossiprpc.SpotifyPlayerReply{}, err
	}
	claim := valkey.NewOwnerLock(client, key+":"+c.before.Current.ID, uuid.NewString())
	if err := claimResult(claim.Acquire(ctx, 15*time.Second)); err != nil {
		return gossiprpc.SpotifyPlayerReply{}, err
	}
	reply, err := p.Next(ctx)
	if reply.Error != "" && classifyHandoff(reply, err) != uncertain {
		release(ctx, claim)
	}
	reply.PreviousID = c.before.Current.ID
	return reply, err
}

func ending(q *gossiprpc.SpotifyQueueReply) bool {
	return q.Playing && q.DurationMS-q.ProgressMS <= 2000
}
