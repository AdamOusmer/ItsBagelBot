// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func catalogTrack() gossiprpc.SpotifyTrack {
	return gossiprpc.SpotifyTrack{
		ID: "t1", Name: "Mr. Brightside", Artists: []string{"The Killers", "Guest"}, ArtistIDs: []string{"killers", "guest"},
		Album: "Hot Fuss", AlbumID: "hotfuss", DurationMS: 222000, Explicit: true,
	}
}

func queuedSong(id, title, artist string) engine.SongEntry {
	song := entry(id, title, "7", "bob")
	song.Artists = []string{artist}
	return song
}

type songRuleCase struct {
	name        string
	rules       string
	queued      []engine.SongEntry
	broadcaster bool
	refusal     string
}

var songRuleCases = []songRuleCase{
	{name: "no rules", rules: `"rules":{}`},
	{name: "a blocked song", rules: `"blocklist":[{"k":"track","id":"t1","n":"x"}]`, refusal: "@alice “Mr. Brightside” is blocked on this channel."},
	{name: "a blocked album", rules: `"blocklist":[{"k":"album","id":"hotfuss"}]`, refusal: "@alice “Mr. Brightside” is blocked on this channel."},
	{name: "a blocked featured artist", rules: `"blocklist":[{"k":"artist","id":"guest"}]`, refusal: "@alice “Mr. Brightside” is blocked on this channel."},
	{name: "an id of another kind", rules: `"blocklist":[{"k":"album","id":"t1"},{"k":"artist","id":""}]`},
	{name: "the blocklist holds for the broadcaster", rules: `"blocklist":[{"k":"track","id":"t1"}]`, broadcaster: true, refusal: "@alice “Mr. Brightside” is blocked on this channel."},
	{name: "a banned viewer", rules: `"bannedViewers":[{"id":"42","n":"alice"}]`, refusal: "@alice you can't request songs on this channel."},
	{name: "another banned viewer", rules: `"bannedViewers":[{"id":"43","n":"alice"}]`},
	{name: "an explicit song", rules: `"rules":{"refuseExplicit":true}`, refusal: "@alice “Mr. Brightside” is marked explicit, and this channel only takes clean songs."},
	{name: "a long song", rules: `"rules":{"maxMinutes":3}`, refusal: "@alice “Mr. Brightside” is too long. The longest song allowed is 3 min."},
	{name: "a song within the length limit", rules: `"rules":{"maxMinutes":4}`},
	{name: "a song within a very long length limit", rules: `"rules":{"maxMinutes":307445735}`},
	{name: "a full artist", rules: `"rules":{"maxPerArtist":1}`, queued: []engine.SongEntry{queuedSong("t2", "Human", "The Killers")},
		refusal: "@alice the queue has enough songs by The Killers, Guest for now (limit: 1)."},
	{name: "room for the artist", rules: `"rules":{"maxPerArtist":2}`, queued: []engine.SongEntry{queuedSong("t2", "Human", "The Killers"), queuedSong("t3", "Hello", "Adele")}},
	{name: "a queued song", rules: `"rules":{"refuseDuplicates":true}`, queued: []engine.SongEntry{queuedSong("t1", "Mr. Brightside", "The Killers")},
		refusal: "@alice “Mr. Brightside” is already in the queue."},
	{name: "another release of a queued song", rules: `"rules":{"refuseDuplicates":true}`, queued: []engine.SongEntry{queuedSong("single", "Mr. Brightside", "The Killers")},
		refusal: "@alice “Mr. Brightside” is already in the queue."},
	{name: "limits skip the broadcaster", rules: `"rules":{"refuseExplicit":true,"maxMinutes":1,"maxPerArtist":1,"refuseDuplicates":true}`, broadcaster: true,
		queued: []engine.SongEntry{queuedSong("t1", "Mr. Brightside", "The Killers")}},
}

func (tc songRuleCase) assertQueue(t *testing.T, store *fakeSongQueue) {
	t.Helper()
	want := len(tc.queued)
	if tc.refusal == "" {
		want++
	}
	assert.Len(t, store.up, want)
}

func TestSongRequestRules(t *testing.T) {
	for _, tc := range songRuleCases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeSongQueue{up: append([]engine.SongEntry(nil), tc.queued...)}
			var badges []string
			if tc.broadcaster {
				badges = []string{"broadcaster"}
			}
			c := withConfig(chatCtx("42", "alice", badges...), "{"+tc.rules+"}")
			text := chatText(t, runChat(t, SongQueue(songDeps(store, srSearchGossip(catalogTrack()))), c, "!sr brightside"))
			tc.assertQueue(t, store)
			if tc.refusal != "" {
				assert.Equal(t, tc.refusal, text)
			}
		})
	}
}

func TestSongRedeemRulesRefund(t *testing.T) {
	for _, tc := range songRuleCases {
		if tc.broadcaster {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeSongQueue{up: append([]engine.SongEntry(nil), tc.queued...)}
			config := songRedeemConfig("rw-sr", `,"allowOffline":true`)
			out := runEvent(t, SongQueue(songDeps(store, srSearchGossip(catalogTrack()))), songRedeemCtx("{"+tc.rules+","+config[1:], "brightside"))
			tc.assertQueue(t, store)
			if tc.refusal != "" {
				assert.Equal(t, tc.refusal+" Your points were refunded.", chatText(t, out))
				assertRefund(t, out)
			}
		})
	}
}

func TestBannedViewerNeverReachesSpotify(t *testing.T) {
	g := srSearchGossip(catalogTrack())
	c := withConfig(chatCtx("42", "alice"), `{"bannedViewers":[{"id":"42"}]}`)
	runChat(t, SongQueue(songDeps(&fakeSongQueue{}, g)), c, "!sr brightside")
	require.Empty(t, g.calls)
}

func TestSongRequestNeverOffersABlockedSong(t *testing.T) {
	store := &fakeSongQueue{}
	c := withConfig(chatCtx("42", "alice"), `{"blocklist":[{"k":"track","id":"selfish"}]}`)
	text := chatText(t, runChat(t, SongQueue(offerDeps(store)), c, "!sr selfish santan dave"))
	require.Equal(t, "@alice I couldn’t find a close match on Spotify.", text)
}
