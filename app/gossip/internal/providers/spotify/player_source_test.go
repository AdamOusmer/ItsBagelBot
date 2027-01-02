// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"io"
	"net/http"
	"testing"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/songqueue"

	"github.com/stretchr/testify/require"
)

func TestPlayerQueueReportsWhereMusicPlays(t *testing.T) {
	mint, _ := newMintServer(t, "tok-1")
	deps := providertest.Deps(providertest.NewMemStore())
	deps.SpotifyKeys = fakeKeys{key: "rt-1"}
	deps.Songs = &songqueue.SpotifyQueueObserver{}
	New(Config{AccountsURL: providertest.Upstream(t, mint), BaseURL: providertest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == playerPath {
			_, _ = io.WriteString(w, `{"is_playing":true,"progress_ms":42000,"shuffle_state":true,"device":{"id":"0123456789","type":"Computer"},"context":{"uri":"spotify:playlist:p"},"item":{"id":"current","duration_ms":180000}}`)
			return
		}
		_, _ = io.WriteString(w, `{"currently_playing":{"id":"current","duration_ms":180000},"queue":[]}`)
	}))}, deps)

	reply, err := deps.Songs.Gossip.ReadQueue(t.Context(), gossiprpc.Request{ChannelID: "2", Progress: true})

	require.NoError(t, err)
	require.EqualValues(t, 42000, reply.ProgressMS)
	require.Equal(t, &gossiprpc.SpotifyPlayerSource{Device: "Computer 01234567", Context: "spotify:playlist:p", Shuffle: true}, reply.Source)
}

func TestPendingSongCheckCostsOneCallWhileItIsNext(t *testing.T) {
	for _, tc := range []struct {
		name, queue string
		want        []string
	}{
		{"still next", `{"currently_playing":{"id":"current"},"queue":[{"id":"other"},{"id":"request"}]}`, []string{queuePath}},
		{"gone", `{"currently_playing":{"id":"current"},"queue":[{"id":"other"}]}`, []string{queuePath, playerPath}},
		{"playing", `{"currently_playing":{"id":"request"},"queue":[{"id":"request"}]}`, []string{queuePath, playerPath}},
		{"no player", `{"queue":[]}`, []string{queuePath}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var log pathLog
			mint, _ := newMintServer(t, "tok-1")
			deps := providertest.Deps(providertest.NewMemStore())
			deps.SpotifyKeys = fakeKeys{key: "rt-1"}
			deps.Songs = &songqueue.SpotifyQueueObserver{}
			New(Config{AccountsURL: providertest.Upstream(t, mint), BaseURL: providertest.Upstream(t, log.wrap(providertest.Respond(http.StatusOK, tc.queue)))}, deps)

			_, err := deps.Songs.Gossip.ReadQueue(t.Context(), gossiprpc.Request{ChannelID: "2", Progress: true, Pending: "request"})

			require.NoError(t, err)
			require.Equal(t, tc.want, log.seen())
		})
	}
}
