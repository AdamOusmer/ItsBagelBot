// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// Production GossipRPC returns provider errors through err, never in the typed reply.
type songQueueErrorGossip struct {
	*fakeGossip
	endpoint string
	err      error
}

func (g songQueueErrorGossip) Call(ctx context.Context, route engine.GossipRoute, req gossiprpc.Request, out any) error {
	if route.Endpoint == g.endpoint {
		return g.err
	}
	return g.fakeGossip.Call(ctx, route, req, out)
}

type songQueueFailureCase struct {
	endpoint string
	text     string
	reason   string
	want     string
}

var songQueueFailureCases = []songQueueFailureCase{
	{"search", "!sr Human", "no Spotify connection on file", "@Cardistry song requests are not set up yet."},
	{"playerqueue", "!sr Human", "no active Spotify device, start playing something first", "@Cardistry Spotify is not playing on any device right now."},
	{"next", "!skip", "Spotify Premium is required for queue control", "@Cardistry song requests need Spotify Premium on this channel."},
	{"nowplaying", "!song", "your Spotify connection needs to be set up again", "@Cardistry song requests are paused until the streamer reconnects Spotify."},
}

func songQueueFailureReply(t *testing.T, tc songQueueFailureCase, g engine.GossipCaller) string {
	t.Helper()
	return songQueueFailureReplyLogged(t, tc, songQueueFailureRun{gossip: g, log: zap.NewNop()})
}

type songQueueFailureRun struct {
	gossip engine.GossipCaller
	log    *zap.Logger
	locale string
}

func songQueueFailureReplyLogged(t *testing.T, tc songQueueFailureCase, run songQueueFailureRun) string {
	t.Helper()
	pending := []engine.SongEntry{{TrackID: "t0", Title: "Existing request", RequesterID: "7"}}
	store := &fakeSongQueue{up: append([]engine.SongEntry(nil), pending...)}
	deps := songDeps(store, run.gossip)

	deps.Log = run.log
	m := SongQueue(deps)
	c := chatCtx("42", "Cardistry", "moderator")
	c.Locale = run.locale
	text := chatText(t, runChat(t, m, c, tc.text))
	assert.Equal(t, pending, store.up, "a refusal must preserve the pending queue")
	assert.Nil(t, store.current, "a failed skip must not advance playback")
	return text
}

func songQueueFailureGossip(tc songQueueFailureCase, failure error) songQueueErrorGossip {
	g := failureBase(tc)
	return songQueueErrorGossip{
		fakeGossip: g,
		endpoint:   tc.endpoint,
		err:        failure,
	}
}

func TestSongQueueRPCFailuresReplyWithChatKeys(t *testing.T) {
	for _, tc := range songQueueFailureCases {
		t.Run(tc.endpoint, func(t *testing.T) {
			failure := fmt.Errorf("gossip call: %w", bus.RPCReplyError{
				Subject: "rpc.gossip.spotify." + tc.endpoint,
				Message: tc.reason,
			})
			text := songQueueFailureReply(t, tc, songQueueFailureGossip(tc, failure))
			assert.Equal(t, tc.want, text)
			assert.NotContains(t, text, "rpc.")
		})
	}
}

func TestSongQueueTransportErrorsStayGeneric(t *testing.T) {
	for _, tc := range songQueueFailureCases {
		t.Run(tc.endpoint, func(t *testing.T) {
			failure := errors.New("connection reset with internal connection details")
			text := songQueueFailureReply(t, tc, songQueueFailureGossip(tc, failure))
			assert.Contains(t, text, "music lookup is down")
			assert.NotContains(t, text, "internal connection details")
		})
	}
}

func checkSongQueueSensitiveError(t *testing.T, tc songQueueFailureCase, sensitive string) {
	t.Helper()
	failure := bus.RPCReplyError{Subject: "rpc.gossip.spotify." + tc.endpoint, Message: sensitive}
	base := failureBase(tc)
	base.replies["spotify."+tc.endpoint] = map[string]string{"error": sensitive}
	for _, g := range []engine.GossipCaller{songQueueFailureGossip(tc, failure), base} {
		text := songQueueFailureReply(t, tc, g)
		assert.Contains(t, text, "music lookup is down")
		assert.NotContains(t, text, sensitive)
		assert.NotContains(t, text, "private-")
		assert.NotContains(t, text, "rpc.")
		assert.NotContains(t, text, "internal.example")
	}
}

func TestSongQueueErrorsDoNotExposeInternalDetails(t *testing.T) {
	for _, tc := range songQueueFailureCases {
		t.Run(tc.endpoint, func(t *testing.T) {
			for _, sensitive := range []string{
				"client_secret=private-secret refresh_token=private-token",
				"request to https://internal.example/token?code=private-code failed: Authorization: Bearer private-token",
				"no active Spotify device, start playing something first; client_secret=private-secret",
			} {
				checkSongQueueSensitiveError(t, tc, sensitive)
			}
		})
	}
}

func TestSongQueueHiddenSpotifyFailuresAreLogged(t *testing.T) {
	const sensitive = "client_secret=private-secret"
	for _, tc := range songQueueFailureCases {
		t.Run(tc.endpoint, func(t *testing.T) {
			failure := bus.RPCReplyError{Subject: "rpc.gossip.spotify." + tc.endpoint, Message: sensitive}
			base := failureBase(tc)
			base.replies["spotify."+tc.endpoint] = map[string]string{"error": sensitive}
			for _, g := range []engine.GossipCaller{songQueueFailureGossip(tc, failure), base} {
				core, logs := observer.New(zap.WarnLevel)
				text := songQueueFailureReplyLogged(t, tc, songQueueFailureRun{gossip: g, log: zap.New(core)})
				assert.Contains(t, text, "music lookup is down")
				assert.True(t, loggedRefusal(logs, sensitive), "a hidden failure must be logged with the channel")
			}
		})
	}
}

func loggedRefusal(logs *observer.ObservedLogs, reason string) bool {
	for _, entry := range logs.FilterField(zap.String("reason", reason)).All() {
		if entry.ContextMap()["broadcaster_id"] == uint64(100) {
			return true
		}
	}
	return false
}

func TestSongQueueSpotifyRefusalWarnIsThrottledPerMinute(t *testing.T) {
	const reason = "mystery refusal"
	gossip := nowPlayingGossip(gossiprpc.SpotifyNowPlayingReply{Error: reason})
	core, logs := observer.New(zap.WarnLevel)
	deps := songDeps(&fakeSongQueue{}, gossip)
	deps.Log = zap.New(core)
	m := SongQueue(deps)
	for range 3 {
		runChat(t, m, chatCtx("42", "alice"), "!song")
	}
	assert.Len(t, logs.FilterField(zap.String("reason", reason)).All(), 1,
		"a refused reason must warn at most once per broadcaster per minute")
}

func TestSongQueueGenericRepliesExpandPlaceholders(t *testing.T) {
	transport := errors.New("connection reset")
	for _, locale := range []string{"en", "fr", "es", "de", "it", "pt-br", "ru"} {
		for _, tc := range songQueueFailureCases {
			t.Run(locale+"/"+tc.endpoint, func(t *testing.T) {
				text := songQueueFailureReplyLogged(t, tc, songQueueFailureRun{gossip: songQueueFailureGossip(tc, transport), log: zap.NewNop(), locale: locale})
				assert.NotContains(t, text, "{")
				assert.Contains(t, text, "@Cardistry")
			})
		}
		t.Run(locale+"/no match", func(t *testing.T) {
			c := chatCtx("42", "Cardistry")
			c.Locale = locale
			text := chatText(t, runChat(t, SongQueue(songDeps(&fakeSongQueue{}, srSearchGossip())), c, "!sr zzzz"))
			assert.NotContains(t, text, "{")
			assert.Contains(t, text, "@Cardistry")
		})
	}
}

func TestSongRequestWithoutMatchLogsTheQuery(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	deps := songDeps(&fakeSongQueue{}, srSearchGossip())
	deps.Log = zap.New(core)
	runChat(t, SongQueue(deps), chatCtx("42", "alice"), "!sr love story taylor swift")
	misses := logs.FilterMessage("songqueue: no song matched").FilterField(zap.String("query", "love story taylor swift")).All()
	require.Len(t, misses, 1)
	assert.Equal(t, uint64(100), misses[0].ContextMap()["broadcaster_id"])
}

func TestAddedSongIsLoggedWithItsTitle(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	deps := songDeps(&fakeSongQueue{}, srSearchGossip(srTrack("t1", "Human", "The Killers")))
	deps.Log = zap.New(core)
	runChat(t, SongQueue(deps), chatCtx("42", "alice"), "!sr human")
	added := logs.FilterMessage("songqueue: song add finished").All()
	require.Len(t, added, 1)
	fields := added[0].ContextMap()
	assert.Equal(t, []any{"t1", "Human", "The Killers"}, []any{fields["track"], fields["title"], fields["artist"]})
}

func failureBase(tc songQueueFailureCase) *fakeGossip {
	g := srSearchGossip(srTrack("t1", "Human", "The Killers"))
	if tc.endpoint == "next" {
		g.replies["spotify.playerqueue"] = gossiprpc.SpotifyQueueReply{Current: &gossiprpc.SpotifyTrack{ID: "external"}, DurationMS: 180000}
	}
	if tc.endpoint == "nowplaying" {
		delete(g.replies, "spotify.playerqueue")
	}
	return g
}
