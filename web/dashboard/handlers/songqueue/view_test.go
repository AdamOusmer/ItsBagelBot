// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/playqueue"
	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/dashboard/handlers/songqueue"
)

const now = int64(1_000_000)

func entry(trackID, requester string, at int64) pkgvalkey.SongQueueEntry {
	return pkgvalkey.SongQueueEntry{TrackID: trackID, Title: trackID, DurationMS: 1000, RequesterID: requester, RequesterName: requester, EnqueuedAt: at}
}

func player(currentID string, upNext ...string) *gossiprpc.SpotifyQueueReply {
	reply := &gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: currentID}}
	for _, id := range upNext {
		reply.UpNext = append(reply.UpNext, gossiprpc.SpotifyTrack{ID: id})
	}
	return reply
}

func titles(rows []songqueue.QueueRow) []string {
	out := []string{}
	for _, row := range rows {
		out = append(out, row.Title)
	}
	return out
}

func TestShapeQueueReconcilesWithSpotify(t *testing.T) {
	old := now - 60_000
	manyOthers := make([]string, 20)
	for i := range manyOthers {
		manyOthers[i] = "other"
	}
	cases := []struct {
		name     string
		doc      pkgvalkey.SongQueueDoc
		live     *gossiprpc.SpotifyQueueReply
		current  string
		upTitles []string
	}{
		{"removes a skipped request", pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{entry("skipped", "alice", old), entry("next", "bob", old)}}, player("external", "next"), "", []string{"next"}},
		{"shows the request Spotify started", pkgvalkey.SongQueueDoc{Current: ptr(entry("old", "alice", old)), Up: []pkgvalkey.SongQueueEntry{entry("skipped", "bob", old), entry("playing", "carol", old)}}, player("playing"), "playing", []string{}},
		{"keeps a recent write", pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{entry("fresh", "alice", now)}}, player("external"), "", []string{"fresh"}},
		{"keeps requests beyond a full window", pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{entry("hidden", "alice", old)}}, player("external", manyOthers...), "", []string{"hidden"}},
		{"uses the stored queue when Spotify is unreadable", pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{entry("waiting", "alice", old)}}, nil, "", []string{"waiting"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			view := songqueue.ShapeQueue(c.doc, c.live, now)
			current := ""
			if view.Current != nil {
				current = view.Current.Title
			}
			if got := fmt.Sprint(titles(view.Up), current); got != fmt.Sprint(c.upTitles, c.current) {
				t.Errorf("up %v current %q, want %v %q", titles(view.Up), current, c.upTitles, c.current)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }

func TestShapeQueueProgress(t *testing.T) {
	cases := []struct {
		name string
		live func() *gossiprpc.SpotifyQueueReply
		want *songqueue.QueueProgress
	}{
		{"attached for the current request", func() *gossiprpc.SpotifyQueueReply {
			live := player("playing")
			live.ProgressMS, live.DurationMS, live.Playing = 42_000, 180_000, true
			return live
		}, &songqueue.QueueProgress{PositionMS: 42_000, DurationMS: 180_000, Playing: true}},
		{"clamped to the duration", func() *gossiprpc.SpotifyQueueReply {
			live := player("playing")
			live.ProgressMS, live.DurationMS = 999_000, 180_000
			return live
		}, &songqueue.QueueProgress{PositionMS: 180_000, DurationMS: 180_000}},
		{"absent from an older service", func() *gossiprpc.SpotifyQueueReply { return player("playing") }, nil},
		{"absent when another track is current", func() *gossiprpc.SpotifyQueueReply {
			live := player("external")
			live.ProgressMS, live.DurationMS = 1, 180_000
			return live
		}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := pkgvalkey.SongQueueDoc{Current: ptr(entry("playing", "alice", now-60_000))}
			got := songqueue.ShapeQueue(doc, c.live(), now).Progress
			if fmt.Sprint(got) != fmt.Sprint(c.want) {
				t.Errorf("progress %v, want %v", got, c.want)
			}
		})
	}
}

func TestPublicSongQueue(t *testing.T) {
	song := func(n int, at int64) pkgvalkey.SongQueueEntry {
		return pkgvalkey.SongQueueEntry{TrackID: fmt.Sprintf("%022d", n), Title: fmt.Sprint("Song ", n), Artists: []string{"A", "B"}, RequesterName: fmt.Sprint("viewer", n), EnqueuedAt: at}
	}
	many := make([]pkgvalkey.SongQueueEntry, 15)
	for i := range many {
		many[i] = song(i+2, int64(1000*(i+2)))
	}
	cases := []struct {
		name string
		doc  pkgvalkey.SongQueueDoc
		want string
	}{
		{"rows carry title, artists, requester and time", pkgvalkey.SongQueueDoc{Current: ptr(song(1, 1000)), Up: []pkgvalkey.SongQueueEntry{song(2, 2000)}},
			"true false 1 {Song 1 A, B viewer1 1000 " + trackHref(1) + "} [{Song 2 A, B viewer2 2000 " + trackHref(2) + "}]"},
		{"a track id that is not a Spotify id gets no link", pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{{TrackID: `local:file"><script>`, Title: "x", EnqueuedAt: 1000}}},
			"true false 1 <nil> [{x   1000 }]"},
		{"an empty document is an empty queue", pkgvalkey.SongQueueDoc{}, "true false 0 <nil> []"},
		{"only ten rows are listed while the total counts all", pkgvalkey.SongQueueDoc{Up: many}, "true false 15 <nil> 10"},
		{"an unknown enqueue time reads as just requested", pkgvalkey.SongQueueDoc{Up: []pkgvalkey.SongQueueEntry{song(2, 0)}}, "true false 1 <nil> [{Song 2 A, B viewer2 5000000 " + trackHref(2) + "}]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			view := songqueue.PublicSongQueue(c.doc, true, 5_000_000)
			current := "<nil>"
			if view.Current != nil {
				current = fmt.Sprint(*view.Current)
			}
			up := fmt.Sprint(view.Up)
			if len(view.Up) == songqueueMaxRows {
				up = fmt.Sprint(len(view.Up))
			}
			if got := fmt.Sprintf("%v %v %v %s %s", view.Open, view.Degraded, view.Total, current, up); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

const songqueueMaxRows = 10

func trackHref(n int) string { return fmt.Sprintf("https://open.spotify.com/track/%022d", n) }

func TestQueueSnapshotOf(t *testing.T) {
	at := time.UnixMilli(5_000_000)
	line := playqueue.Snapshot{
		State: playqueue.State{Open: true, CalledAt: at.Add(-4 * time.Minute)}, Total: 3,
		Playing: []playqueue.Entry{{ID: "1", Login: "alice", Name: "Alice", Note: "secret"}},
		Waiting: []playqueue.Entry{{ID: "2", Login: "bob", Name: "bob", At: 1000, Note: "secret"}, {ID: "3", Login: "panda_jp", Name: "パンダ", At: 2000}},
	}
	cases := []struct{ name, config, want string }{
		{"the line hides player details", `{}`, `{"open":true,"total":3,"random":false,"playing":["Alice"],"entries":[{"login":"bob","joinedAt":1000},{"login":"panda_jp","joinedAt":2000}],"degraded":false,"at":5000000}`},
		{"a game length adds the wait", `{"gameMinutes":"10"}`, `{"open":true,"total":3,"random":false,"playing":["Alice"],"entries":[{"login":"bob","joinedAt":1000,"wait":360},{"login":"panda_jp","joinedAt":2000,"wait":960}],"degraded":false,"at":5000000}`},
		{"a random draw has no wait", `{"gameMinutes":"10","order":"random"}`, `{"open":true,"total":3,"random":true,"playing":["Alice"],"entries":[{"login":"bob","joinedAt":1000},{"login":"panda_jp","joinedAt":2000}],"degraded":false,"at":5000000}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rules, err := playqueue.ParseSettings([]byte(c.config))
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(songqueue.QueueSnapshotOf(line, rules, at))
			if err != nil || string(got) != c.want {
				t.Errorf("got %s (%v), want %s", got, err, c.want)
			}
		})
	}
}

func TestCanonicalPath(t *testing.T) {
	cases := []struct{ path, query, login, want string }{
		{"/@SomeChannel", "", "somechannel", "/somechannel"},
		{"/queue/SomeChannel", "lang=fr", "somechannel", "/queue/somechannel?lang=fr"},
		{"/sr/@SomeChannel", "lang=fr", "somechannel", "/sr/somechannel?lang=fr"},
	}
	for _, c := range cases {
		if got := songqueue.CanonicalPath(&url.URL{Path: c.path, RawQuery: c.query}, c.login); got != c.want {
			t.Errorf("CanonicalPath(%q, %q) = %q, want %q", c.path, c.query, got, c.want)
		}
	}
}
