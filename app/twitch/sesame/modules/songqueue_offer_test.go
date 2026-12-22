// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/require"
)

type fakeSongOffers map[engine.SongOfferKey]gossiprpc.SpotifyTrack

func (f fakeSongOffers) Offer(_ context.Context, key engine.SongOfferKey, track gossiprpc.SpotifyTrack) error {
	f[key] = track
	return nil
}

func (f fakeSongOffers) Take(_ context.Context, key engine.SongOfferKey) (gossiprpc.SpotifyTrack, bool, error) {
	track, found := f[key]
	delete(f, key)
	return track, found, nil
}

func offerDeps(store *fakeSongQueue) engine.Deps {
	gossip := srSearchGossip()
	closest := srTrack("selfish", "Selfish", "Dave")
	gossip.replies["spotify.search"] = gossiprpc.SpotifySearchReply{Closest: &closest, ResolvedAs: "text"}
	deps := songDeps(store, gossip)
	deps.SongOffers = fakeSongOffers{}
	return deps
}

func TestSongRequestOffersTheClosestSong(t *testing.T) {
	store := &fakeSongQueue{}
	m := SongQueue(offerDeps(store))

	require.Equal(t, "@alice did you mean “Selfish” by Dave? Type !sr yes to add it.",
		chatText(t, runChat(t, m, chatCtx("42", "alice"), "!sr selfish santan dave")))
	require.Empty(t, store.up, "an offer queues nothing")

	runChat(t, m, chatCtx("43", "bob"), "!sr yes")
	require.Empty(t, store.up, "another viewer cannot accept the offer")

	runChat(t, m, chatCtx("42", "alice"), "!sr YES")
	require.Len(t, store.up, 1)
	require.Equal(t, "selfish", store.up[0].TrackID)
	require.Equal(t, "42", store.up[0].RequesterID)
}

func TestSongRedeemOffersOnlyWhenChatRequestsAreOpen(t *testing.T) {
	for _, tc := range []struct{ name, sr, want string }{
		{"chat open", `{"enabled":true}`, "@alice did you mean “Selfish” by Dave? Type !sr yes to add it. Your points were refunded."},
		{"chat closed", `{"enabled":false}`, "@alice I couldn’t find a close match on Spotify. Your points were refunded."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeSongQueue{}
			config := `{"sr":` + tc.sr + `,"redeem":{"enabled":true,"rewardId":"rw-sr","onRedeem":"fulfill","allowOffline":true}}`
			out := runEvent(t, SongQueue(offerDeps(store)), songRedeemCtx(config, "selfish santan dave"))
			require.Equal(t, tc.want, chatText(t, out))
			require.Empty(t, store.up)
		})
	}
}
