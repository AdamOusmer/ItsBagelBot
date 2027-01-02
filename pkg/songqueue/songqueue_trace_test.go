// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
	vk "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

func TestSentSongChecksAreKeptWithWhatIsPlaying(t *testing.T) {
	r := newHandoff(t)
	r.observe(t)
	r.player.state.UpNext = []gossiprpc.SpotifyTrack{{ID: "other"}, {ID: "one"}}
	r.observe(t)
	r.player.state = gossiprpc.SpotifyQueueReply{
		Current: &gossiprpc.SpotifyTrack{ID: "skipped-to"}, Playing: true, DurationMS: 180000,
		Source: &gossiprpc.SpotifyPlayerSource{Device: "Computer"},
	}
	r.observe(t)

	raw, err := valkey.ListAll(t.Context(), r.observer.Valkey, "songwatch:trace:"+strconv.FormatUint(r.channel, 10))
	require.NoError(t, err)
	type check struct {
		Track   string                         `json:"tid"`
		Ahead   int                            `json:"ahead"`
		Current gossiprpc.SpotifyTrack         `json:"current"`
		Source  *gossiprpc.SpotifyPlayerSource `json:"source"`
	}
	got := make([]check, len(raw))
	for i := range raw {
		require.NoError(t, codec.UnmarshalFromString(raw[i], &got[i]))
	}
	require.Equal(t, []check{
		{"one", -1, gossiprpc.SpotifyTrack{ID: "skipped-to"}, &gossiprpc.SpotifyPlayerSource{Device: "Computer"}},
		{"one", 1, gossiprpc.SpotifyTrack{ID: "playlist"}, nil},
	}, got)
}

type brokenTrace struct{ vk.Client }

func (brokenTrace) DoMulti(_ context.Context, cmds ...vk.Completed) []vk.ValkeyResult {
	return []vk.ValkeyResult{vk.NewErrorResult(errors.New("trace down"))}
}

func TestFailedTraceDoesNotStopRequests(t *testing.T) {
	r := newHandoff(t)
	r.observe(t)
	r.observer.Log = zap.NewNop()
	r.observer.Valkey = brokenTrace{r.observer.Valkey}
	r.player.state.Current = &gossiprpc.SpotifyTrack{ID: "one"}
	r.observe(t)
	require.Equal(t, []string{"one", "two"}, r.player.writes)
}
