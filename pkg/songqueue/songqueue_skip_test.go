// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
)

type skipSession struct {
	r     handoffRig
	reads int
	calls atomic.Int32
}

func (s *skipSession) player() songqueue.Player {
	return songqueue.Player{
		Read: func(context.Context) *gossiprpc.SpotifyQueueReply {
			s.reads++
			q := s.r.player.state
			return &q
		},
		Next: func(context.Context) (gossiprpc.SpotifyPlayerReply, error) {
			s.calls.Add(1)
			return gossiprpc.SpotifyPlayerReply{}, nil
		},
	}
}

func (s *skipSession) run(ctx context.Context, p songqueue.Player) error {
	_, err := songqueue.Skip(ctx, s.r.observer.Valkey, strconv.FormatUint(s.r.channel, 10), p)
	return err
}

func TestSongHandoffSkipPlaybackChanges(t *testing.T) {
	for _, tc := range []struct {
		name    string
		current string
		next    string
		allowed bool
	}{
		{"desktop advanced to request", "one", "two", false},
		{"desktop changed playlist", "other", "one", false},
		{"accepted but invisible", "playlist", "", false},
		{"personal track first", "playlist", "personal", false},
		{"confirmed head", "playlist", "one", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := skipSession{r: newHandoff(t)}
			ctx := t.Context()
			s.r.player.state.ProgressMS = 25000
			s.r.player.duringWrite = func() {
				s.r.player.state.Current = &gossiprpc.SpotifyTrack{ID: tc.current}
				if tc.next != "" {
					s.r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: tc.next}}
				}
			}
			client := &skipWaitClient{Client: s.r.observer.Valkey, afterWrite: func() {
				_, err := s.r.observer.Observe(ctx, s.r.channel, false)
				require.NoError(t, err)
			}}
			_, err := songqueue.Skip(ctx, client, strconv.FormatUint(s.r.channel, 10), s.player())
			require.Equal(t, tc.allowed, err == nil)
			require.Equal(t, map[bool]int32{false: 0, true: 1}[tc.allowed], s.calls.Load())
			require.Equal(t, []string{"one"}, s.r.player.writes)
		})
	}
}

func TestSongHandoffSkipConcurrent(t *testing.T) {
	s := skipSession{r: newHandoff(t)}
	ctx := t.Context()
	_, err := s.r.observer.Observe(ctx, s.r.channel, false)
	require.NoError(t, err)
	s.r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "one"}}
	player := s.player()
	started := make(chan struct{})
	finish := make(chan struct{})
	var once sync.Once
	player.Next = func(context.Context) (gossiprpc.SpotifyPlayerReply, error) {
		s.calls.Add(1)
		once.Do(func() { close(started); <-finish })
		return gossiprpc.SpotifyPlayerReply{}, nil
	}
	done := make(chan error, 1)
	go func() { done <- s.run(ctx, player) }()
	select {
	case <-started:
	case err := <-done:
		t.Fatalf("skip stopped before Next: %v", err)
	case <-time.After(3 * time.Second):
		t.Fatal("Next did not start")
	}
	second := s.run(ctx, s.player())
	close(finish)
	require.NoError(t, <-done)
	require.Error(t, second)
	require.Error(t, s.run(ctx, s.player()))
	require.EqualValues(t, 1, s.calls.Load())
}

func TestSongHandoffSkipDelayedVisibility(t *testing.T) {
	s := skipSession{r: newHandoff(t)}
	ctx := t.Context()
	_, err := s.r.observer.Observe(ctx, s.r.channel, false)
	require.NoError(t, err)
	p := s.player()
	read := p.Read
	p.Read = func(ctx context.Context) *gossiprpc.SpotifyQueueReply {
		q := read(ctx)
		if s.reads == 3 {
			q.UpNext = []gossiprpc.SpotifyTrack{{ID: "one"}}
		}
		return q
	}
	require.NoError(t, s.run(ctx, p))
	require.EqualValues(t, 1, s.calls.Load())
	require.Equal(t, 3, s.reads)
}

func TestSongHandoffGraceSurvivesDesktopSkip(t *testing.T) {
	r := newHandoff(t)
	ctx := t.Context()
	r.player.state.ProgressMS = 25000
	first, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	require.InDelta(t, 10, first.HandoffIn.Seconds(), 0.5)
	r.player.state.Current = &gossiprpc.SpotifyTrack{ID: "computer-next"}
	r.player.state.ProgressMS = 0
	after, err := r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	require.LessOrEqual(t, after.HandoffIn, first.HandoffIn)
	require.Empty(t, r.player.writes)
	doc := valkey.SongQueueDocument(strconv.FormatUint(r.channel, 10))
	doc.TTL = time.Hour
	expireGrace(t, doc, r)
	_, err = r.observer.Observe(ctx, r.channel, false)
	require.NoError(t, err)
	require.Equal(t, []string{"one"}, r.player.writes)
}

func expireGrace(t *testing.T, doc valkey.CASDocument, r handoffRig) {
	t.Helper()
	err := doc.Update(t.Context(), r.observer.Valkey, func(raw string) (string, error) {
		var q valkey.SongQueueDoc
		if err := codec.Unmarshal([]byte(raw), &q); err != nil {
			return "", err
		}
		q.Waiting[0].EnqueuedAt = time.Now().Add(-11 * time.Second).UnixMilli()
		return codec.MarshalToString(q)
	})
	require.NoError(t, err)
}

func TestSongHandoffSkipEndAndRefusal(t *testing.T) {
	s := skipSession{r: newHandoff(t)}
	ctx := t.Context()
	_, err := s.r.observer.Observe(ctx, s.r.channel, false)
	require.NoError(t, err)
	s.r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "one"}}
	s.r.player.state.ProgressMS = 179900
	require.ErrorIs(t, s.run(ctx, s.player()), valkey.ErrSongPlaybackChanged)
	require.Zero(t, s.calls.Load())
	s.r.player.state.ProgressMS = 100000
	denied := s.player()
	denied.Next = func(context.Context) (gossiprpc.SpotifyPlayerReply, error) {
		return gossiprpc.SpotifyPlayerReply{Error: "no active device", Code: gossiprpc.SpotifyCodeNoDevice}, nil
	}
	require.NoError(t, s.run(ctx, denied))
	require.NoError(t, s.run(ctx, s.player()))
	require.EqualValues(t, 1, s.calls.Load())
}
