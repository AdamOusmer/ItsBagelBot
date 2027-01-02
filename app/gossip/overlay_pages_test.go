// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/overlays"
	"ItsBagelBot/internal/domain/overlays/feed"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestOverlayPagesSeparateTemplatesOnOneChannel(t *testing.T) {
	nc := testnats.Connect(t)
	frames, err := nc.SubscribeSync(overlaysrpc.StateSubject("77"))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w := jobsWiring{ctx: ctx, hubURL: nc.ConnectedUrl(), log: zap.NewNop()}
	songs := newSongPages()
	ranked := &overlayPages[feed.RankedFrame]{template: overlays.TemplateMCSR, queue: "gossip-mcsr"}
	require.ErrorIs(t, ranked.publish(ctx, "77", feed.RankedFrame{}), errOverlayDown)
	var misrouted atomic.Int32
	var songsReady, rankedReady atomic.Bool
	songs.onPresence = func(ctx context.Context, id uint64, n overlaysrpc.Presence) error {
		if n.Template != "songqueue" || n.State != overlaysrpc.PresenceOpen {
			misrouted.Add(1)
		}
		songsReady.Store(true)
		return songs.ShowSongs(ctx, id, feed.SongFrame{Playing: true})
	}
	ranked.onPresence = func(ctx context.Context, id uint64, n overlaysrpc.Presence) error {
		if n.Template != "mcsr" || n.State != overlaysrpc.PresenceAlive {
			misrouted.Add(1)
		}
		rankedReady.Store(true)
		return ranked.publish(ctx, strconv.FormatUint(id, 10), feed.RankedFrame{Active: true})
	}
	connect := func(url string) (*nats.Conn, error) { return nats.Connect(url, nats.PermissionErrOnSubscribe(true)) }
	done := make(chan error, 2)
	go func() { done <- songs.run(w, connect) }()
	go func() { done <- ranked.run(w, connect) }()
	const subject = "overlays.presence.77"
	const songOpen = `{"template":"songqueue","session":"a","state":"open"}`
	const rankedAlive = `{"template":"mcsr","session":"b","state":"alive"}`
	require.Eventually(t, func() bool {
		_ = nc.Publish("overlays.presence.78", []byte(songOpen))
		_ = nc.Publish("overlays.presence.78", []byte(rankedAlive))
		return songsReady.Load() && rankedReady.Load()
	}, 3*time.Second, 20*time.Millisecond)
	for _, bad := range []struct{ subject, body string }{
		{subject, `{"template":"songqueue","session":"a","state":"invalid"}`},
		{subject, `{"template":"mcsr","session":"","state":"open"}`},
		{"overlays.presence.077", `{"template":"mcsr","session":"b","state":"open"}`},
	} {
		require.NoError(t, nc.Publish(bad.subject, []byte(bad.body)))
	}
	require.NoError(t, nc.Publish(subject, []byte(songOpen)))
	require.NoError(t, nc.Publish(subject, []byte(rankedAlive)))
	require.True(t, receivedBoth(frames))
	require.Zero(t, misrouted.Load())
	cancel()
	waitForSubscribers(t, done)
	require.ErrorIs(t, ranked.publish(ctx, "77", feed.RankedFrame{}), errOverlayDown)
}

func waitForSubscribers(t *testing.T, done <-chan error) {
	t.Helper()
	for range 2 {
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(time.Second):
			t.Fatal("overlay subscriber did not stop")
		}
	}
}

func receivedBoth(frames *nats.Subscription) bool {
	types := map[string]bool{}
	for range 2 {
		msg, err := frames.NextMsg(3 * time.Second)
		if err != nil {
			return false
		}
		var frame struct {
			Type string
			Data struct{ Playing, Active bool }
		}
		if codec.Unmarshal(msg.Data, &frame) != nil {
			return false
		}
		types[frame.Type] = frame.Data.Playing || frame.Data.Active
	}
	return types["songs"] && types["mcsr"]
}
