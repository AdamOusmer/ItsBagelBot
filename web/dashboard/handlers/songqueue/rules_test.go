// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/handlers/songqueue"
)

const (
	trackID  = "0demotrack000000000001"
	artistID = "0demoartist00000000001"
	albumID  = "0demoalbum000000000001"
)

func TestSongRulesRoundTrip(t *testing.T) {
	rules := songqueue.SongRules{MaxPerArtist: ptr(2), MaxMinutes: ptr(8), RefuseExplicit: true, RefuseDuplicates: true}
	store := songqueue.NewStore(newBackend(map[string]any{}), "1")
	for _, want := range []songqueue.SongRules{rules, {}} {
		_, err := store.SaveLimits(t.Context(), nil, songqueue.Limits{Rules: want})
		require.NoError(t, err)
		view, err := store.Read(t.Context())
		require.NoError(t, err)
		require.Equal(t, want, view.Rules)
	}
}

func TestSongListsKeepOtherSettings(t *testing.T) {
	backend := newBackend(map[string]any{"maxDepth": float64(9)})
	backend.enabled = false
	store := songqueue.NewStore(backend, "1")
	track := songqueue.SongBlock{Kind: "track", ID: trackID, Name: " Rise\nSlowly "}
	album := songqueue.SongBlock{Kind: "album", ID: albumID, Name: strings.Repeat("é", 80)}
	viewer := songqueue.BannedViewer{ID: "42", Name: "alice"}

	_, err := store.Block(t.Context(), []songqueue.SongBlock{track, album, track})
	require.NoError(t, err)
	_, err = store.Ban(t.Context(), []songqueue.BannedViewer{viewer, viewer})
	require.NoError(t, err)
	view, err := store.Read(t.Context())
	require.NoError(t, err)
	require.Equal(t, songqueue.View{
		Sr: view.Sr, Redeem: view.Redeem, MaxDepth: ptr(9), BannedViewers: []songqueue.BannedViewer{viewer},
		Blocklist: []songqueue.SongBlock{{Kind: "track", ID: trackID, Name: "Rise Slowly"}, {Kind: "album", ID: albumID, Name: strings.Repeat("é", 64)}},
	}, view)

	_, err = store.Unblock(t.Context(), []songqueue.SongBlock{track, album})
	require.NoError(t, err)
	_, err = store.Unban(t.Context(), []songqueue.BannedViewer{viewer})
	require.NoError(t, err)
	view, err = store.Read(t.Context())
	require.NoError(t, err)
	require.Empty(t, view.Blocklist)
	require.Empty(t, view.BannedViewers)
}

func TestSongListRefusals(t *testing.T) {
	cases := []struct {
		name     string
		conflict bool
		err      error
		code     string
	}{
		{"another tab saved first", true, nil, "conflict"},
		{"the config is full", false, rpc.Refusal("too big", rpc.CodeInvalid), "list_full"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			backend := newBackend(map[string]any{})
			backend.conflict, backend.patchErr = c.conflict, c.err
			result, err := songqueue.NewStore(backend, "1").Ban(t.Context(), []songqueue.BannedViewer{{ID: "42"}})
			require.NoError(t, err)
			require.Equal(t, songqueue.Result{Code: c.code}, result)
		})
	}
}

func TestSongListActionsRefuseMalformedEntries(t *testing.T) {
	g := songRig(t)
	for action, entries := range map[string][]string{
		"block": {"", "[]", "{", `[{"k":"playlist","id":"` + trackID + `"}]`, `[{"k":"track","id":"short"}]`, `[{"k":"track","id":"0demotrack00000000000/"}]`},
		"ban":   {"", "[]", `[{"id":"0"}]`, `[{"id":"alice"}]`, `[{"id":"42"},{"id":"-1"}]`},
	} {
		for _, raw := range entries {
			g.Client.PostJSON("/songqueue?/"+action, map[string]string{"entries": raw}).AssertStatus(400).
				AssertExactJSON(map[string]any{"ok": false, "code": "invalid_selection"})
		}
	}
}

func TestSongLookup(t *testing.T) {
	g := songRig(t)
	gossip := g.Svc.Config.Subjects.Gossip
	g.AnswerFunc(t, gossip+".spotify.search", func([]byte) string {
		return `{"tracks":[{"id":"` + trackID + `","name":"Rise Slowly","artists":["The Proofers"],"artist_ids":["` + artistID + `"],"album":"First Batch","album_id":"` + albumID + `"}]}`
	})
	g.AnswerFunc(t, gossip+".spotify.artist", func([]byte) string { return `{"artist":{"id":"` + artistID + `","name":"The Proofers"}}` })
	cases := []struct{ kind, query, wantKind, wantID string }{
		{"track", "rise slowly", "track", trackID},
		{"artist", "rise slowly", "artist", artistID},
		{"album", "rise slowly", "album", albumID},
		{"track", "https://open.spotify.com/intl-fr/artist/" + artistID + "?si=x", "artist", artistID},
	}
	for _, c := range cases {
		g.Client.GetJSON("/songqueue/lookup?kind="+c.kind+"&q="+url.QueryEscape(c.query)).AssertOK().
			AssertHeader("Cache-Control", "no-store").
			AssertJSONPath("matches.0.k", c.wantKind).AssertJSONPath("matches.0.id", c.wantID)
	}
	for _, query := range []string{"kind=playlist&q=x", "kind=track&q=", "kind=track&q=" + strings.Repeat("a", 201)} {
		g.Client.GetJSON("/songqueue/lookup?" + query).AssertStatus(400)
	}
}

func TestSongLookupMatches(t *testing.T) {
	track := gossiprpc.SpotifyTrack{ID: trackID, Name: "Rise Slowly", Artists: []string{"The Proofers"}, ArtistIDs: []string{artistID}, Album: "First Batch", AlbumID: albumID}
	stale := gossiprpc.SpotifyTrack{ID: trackID, Name: "Rise Slowly", Artists: []string{"The Proofers"}}
	cases := []struct {
		name, kind string
		reply      gossiprpc.SpotifySearchReply
		want       int
	}{
		{"one artist across two songs", "artist", gossiprpc.SpotifySearchReply{Tracks: []gossiprpc.SpotifyTrack{track, track}}, 1},
		{"the closest song when nothing matched", "track", gossiprpc.SpotifySearchReply{Closest: &track}, 1},
		{"a reply without artist ids", "artist", gossiprpc.SpotifySearchReply{Tracks: []gossiprpc.SpotifyTrack{stale}}, 0},
		{"a reply without an album id", "album", gossiprpc.SpotifySearchReply{Tracks: []gossiprpc.SpotifyTrack{stale}}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Len(t, songqueue.LookupMatches(c.kind, c.reply), c.want)
		})
	}
}

func TestSongViewerLookupRefusesInvalidNames(t *testing.T) {
	songRig(t).Client.GetJSON("/songqueue/viewer?login=not+a+login").AssertNotFound()
}

func TestSongLookupsNeedASectionGrant(t *testing.T) {
	g := delegateWithoutSongs(t)
	for _, path := range []string{"/songqueue/lookup?kind=track&q=x", "/songqueue/viewer?login=alice"} {
		g.Client.GetJSON(path).AssertRedirect("/commands")
	}
}
