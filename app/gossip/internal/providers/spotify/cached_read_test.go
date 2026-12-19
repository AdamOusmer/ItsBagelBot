// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/require"
)

type checkedConnection struct {
	core.Store
	tokenReads atomic.Int32
	checks     atomic.Int32
	revoked    atomic.Bool
}

func (s *checkedConnection) Get(ctx context.Context, key string) ([]byte, bool, error) {
	if strings.HasPrefix(key, core.Key(providerName, "token", "2:")) {
		s.tokenReads.Add(1)
	}
	return s.Store.Get(ctx, key)
}

func (s *checkedConnection) Credentials(ctx context.Context, channel string) (core.SpotifyCredentials, error) {
	s.checks.Add(1)
	if s.revoked.Load() {
		return fakeKeys{}.Credentials(ctx, channel)
	}
	return fakeKeys{key: "refresh"}.Credentials(ctx, channel)
}

func TestCatalogHitRechecksConnectionWithoutTokenRead(t *testing.T) {
	store := &checkedConnection{Store: providertest.NewMemStore()}
	deps := providertest.Deps(store)
	deps.SpotifyKeys = store
	mint, mints := newMintServer(t, "tok")
	cfg := Config{AccountsURL: providertest.Upstream(t, mint), BaseURL: providertest.Upstream(t, providertest.Respond(http.StatusOK, brightsideBody))}
	p := New(cfg, deps)
	req := gossiprpc.Request{ChannelID: "2", TrackID: "3n3Ppam7vgaVa1iaRUc9Lp"}
	for range 2 {
		reply := providertest.Call[gossiprpc.SpotifyTrackReply](t, p, "track", req)
		require.Empty(t, reply.Error)
		require.Equal(t, req.TrackID, reply.Track.ID)
	}
	store.revoked.Store(true)
	denied := providertest.Call[gossiprpc.SpotifyTrackReply](t, p, "track", req)
	require.Contains(t, denied.Error, "no Spotify connection")
	require.EqualValues(t, 3, store.checks.Load())
	require.EqualValues(t, 1, store.tokenReads.Load())
	require.EqualValues(t, 1, mints.Load())
}
