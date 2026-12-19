// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
)

type skipUpstream struct {
	reads    atomic.Int32
	writes   atomic.Int32
	advanced bool
}

func (s *skipUpstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == nextPath {
		s.writes.Add(1)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.URL.Path == queuePath {
		s.reads.Add(1)
	}
	id := "playlist"
	if s.advanced && s.reads.Load() > 1 {
		id = "request"
	}
	if r.URL.Path == queuePath {
		fmt.Fprintf(w, `{"currently_playing":{"id":"%s","name":"Track"},"queue":[{"id":"request","name":"Requested"}]}`, id)
		return
	}
	fmt.Fprintf(w, `{"is_playing":true,"progress_ms":1000,"item":{"id":"%s","name":"Track","duration_ms":180000}}`, id)
}

func TestSpotifyAuthoritativeSkip(t *testing.T) {
	for _, tc := range []struct {
		name     string
		advanced bool
		code     string
		writes   int32
	}{
		{"desktop skip", true, "queue_changed", 0},
		{"stable", false, "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			client := valkeytest.Spawn(t)
			doc := valkey.SongQueueDocument("42")
			doc.TTL = time.Hour
			ok, err := doc.Swap(ctx, client, "", `{"up":[{"tid":"request","request_id":"r"}]}`)
			require.NoError(t, err)
			require.True(t, ok)
			upstream := &skipUpstream{advanced: tc.advanced}
			mint, _ := newMintServer(t, "tok-1")
			deps := providertest.Deps(providertest.NewMemStore())
			deps.SpotifyKeys = fakeKeys{key: "rt-1"}
			deps.Songs = &songqueue.SpotifyQueueObserver{Valkey: client, Songs: songqueue.NewValkeySongQueueStore(client, time.Hour, nil)}
			p := New(Config{BaseURL: providertest.Upstream(t, upstream), AccountsURL: providertest.Upstream(t, mint)}, deps)
			for _, ep := range p.Endpoints() {
				require.NotEqual(t, "queue", ep.Name)
			}
			reply := providertest.Call[gossiprpc.SpotifyPlayerReply](t, p, "next", gossiprpc.Request{ChannelID: "42"})
			require.Equal(t, tc.code, reply.Code, reply.Error)
			require.Equal(t, tc.writes, upstream.writes.Load())
			if tc.advanced {
				q, err := valkey.ReadSongQueueDoc(ctx, client, "42")
				require.NoError(t, err)
				require.NotNil(t, q.Current)
				require.Equal(t, "r", q.Current.RequestID)
			}
		})
	}
}

func TestSpotifyInvalidChannelCannotReachPlayer(t *testing.T) {
	upstream := &skipUpstream{}
	replicas := spotifyReplicas(t, upstream)
	ctx := t.Context()
	for _, id := range []string{"", "0", "042", "-42", " 42"} {
		reply := replicas[0].read(ctx, id)
		require.NotEmpty(t, reply.Error)
		skip := replicas[1].next(ctx, gossiprpc.Request{ChannelID: id}).(gossiprpc.SpotifyPlayerReply)
		require.NotEmpty(t, skip.Error)
	}
	require.Zero(t, upstream.reads.Load())
	require.Zero(t, upstream.writes.Load())
}

func TestBridgeQueueRequiresLegacyRequest(t *testing.T) {
	c := valkeytest.Spawn(t)
	var posts atomic.Int32
	url := providertest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == queuePath {
			posts.Add(1)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mint, _ := newMintServer(t, "token")
	deps := providertest.Deps(providertest.NewMemStore())
	deps.SpotifyKeys = fakeKeys{key: "test"}
	deps.Songs = &songqueue.SpotifyQueueObserver{Valkey: c, Songs: songqueue.NewValkeySongQueueStore(c, time.Hour, nil)}
	p := New(Config{Bridge: true, BaseURL: url, AccountsURL: providertest.Upstream(t, mint)}, deps)
	d := valkey.CASDocument{Key: "songqueue:doc:42", TTL: time.Hour}
	raw := `{"up":[{"tid":"a"}]}`
	ok, err := d.Swap(t.Context(), c, "", raw)
	require.NoError(t, err)
	require.True(t, ok)
	for _, tc := range []struct {
		channel, track string
		accepted       bool
	}{{"42", "b", false}, {"43", "a", false}, {"42", "a", true}} {
		r := providertest.Call[gossiprpc.SpotifyPlayerReply](t, p, "queue", gossiprpc.Request{ChannelID: tc.channel, TrackID: tc.track})
		require.Equal(t, tc.accepted, r.Error == "")
	}
	require.Equal(t, int32(1), posts.Load())
}
