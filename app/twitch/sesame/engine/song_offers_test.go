// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine_test

import (
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/valkeytest"

	"github.com/stretchr/testify/require"
)

func TestSongOfferBelongsToOneViewerAndIsTakenOnce(t *testing.T) {
	offers := engine.NewValkeySongOffers(valkeytest.Spawn(t))
	alice := engine.SongOfferKey{Channel: 100, Viewer: "42"}
	track := gossiprpc.SpotifyTrack{ID: "t1", Name: "Paprika", Artists: []string{"Kenshi Yonezu"}}
	require.NoError(t, offers.Offer(t.Context(), alice, track))

	for _, step := range []struct {
		name string
		key  engine.SongOfferKey
		want bool
	}{
		{"another viewer", engine.SongOfferKey{Channel: 100, Viewer: "43"}, false},
		{"another channel", engine.SongOfferKey{Channel: 101, Viewer: "42"}, false},
		{"the viewer", alice, true},
		{"the viewer again", alice, false},
	} {
		got, taken, err := offers.Take(t.Context(), step.key)
		require.NoError(t, err, step.name)
		require.Equal(t, step.want, taken, step.name)
		if taken {
			require.Equal(t, track, got, step.name)
		}
	}
}
