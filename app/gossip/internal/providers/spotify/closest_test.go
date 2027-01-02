// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"net/http"
	"testing"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
)

type catalogTrack struct {
	id, title, artist string
	unplayable        bool
}

func catalogBody(t *testing.T, tracks []catalogTrack) string {
	t.Helper()
	items := make([]map[string]any, len(tracks))
	for i, track := range tracks {
		items[i] = map[string]any{"id": track.id, "name": track.title, "artists": []map[string]string{{"id": track.artist, "name": track.artist}}, "is_playable": !track.unplayable}
	}
	body, err := codec.Marshal(map[string]any{"tracks": map[string]any{"items": items}})
	require.NoError(t, err)
	return string(body)
}

func TestSearchWithoutAMatchReportsTheClosestTrack(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		tracks      []catalogTrack
		want        string
	}{
		{"extra artist name", "Santan Dave - Selfish", []catalogTrack{{id: "other", title: "Location", artist: "Dave"}, {id: "selfish", title: "Selfish", artist: "Dave"}}, "selfish"},
		{"spotify order breaks ties", "Artist - Song Extra", []catalogTrack{{id: "first", title: "Song", artist: "Artist"}, {id: "second", title: "Song", artist: "Artist"}}, "first"},
		{"accents and apostrophes", "Indila - Premiere l'ego", []catalogTrack{{id: "accent", title: "Première L’Ego Live", artist: "Indila"}}, "accent"},
		{"unplayable is skipped", "Dave - Selfish now", []catalogTrack{{id: "blocked", title: "Selfish", artist: "Dave", unplayable: true}}, ""},
		{"too little in common", "send a link - for something to react to", []catalogTrack{{id: "noise", title: "Something", artist: "Nobody"}}, ""},
		{"a match needs no offer", "Dave - Selfish", []catalogTrack{{id: "selfish", title: "Selfish", artist: "Dave"}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newPlayerProvider(t, providertest.Respond(http.StatusOK, catalogBody(t, tc.tracks)))
			reply := providertest.Call[gossiprpc.SpotifySearchReply](t, p, "search", gossiprpc.Request{ChannelID: "2", Query: tc.query, Limit: 1})
			require.Empty(t, reply.Error)
			got := ""
			if reply.Closest != nil {
				got = reply.Closest.ID
				require.Equal(t, reply.Closest.Artists, reply.Closest.ArtistIDs)
			}
			require.Equal(t, tc.want, got)
		})
	}
}
