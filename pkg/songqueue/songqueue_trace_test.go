// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestSentSongCheckIsLoggedWithWhatIsPlaying(t *testing.T) {
	r := newHandoff(t)
	core, logs := observer.New(zap.InfoLevel)
	r.observer.Log = zap.New(core)
	observe := func() {
		_, err := r.observer.Observe(t.Context(), r.channel, false)
		require.NoError(t, err)
	}
	observe()
	require.Zero(t, logs.Len())

	r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "other"}, {ID: "one"}}
	observe()
	r.player.state = gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "skipped-to"}, Playing: true, DurationMS: 180000}
	observe()

	var got [][2]any
	for _, entry := range logs.FilterMessage("sent song check").All() {
		fields := entry.ContextMap()
		got = append(got, [2]any{fields["playing"], fields["songs_ahead"]})
	}
	require.Equal(t, [][2]any{{"playlist", int64(1)}, {"skipped-to", int64(-1)}}, got)
}
