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

type rotatingApp struct{ secret atomic.Value }

func (a *rotatingApp) Credentials(context.Context, string) (core.SpotifyCredentials, error) {
	return core.SpotifyCredentials{ClientID: "cid", ClientSecret: a.secret.Load().(string), RefreshToken: "refresh"}, nil
}

func TestANewClientSecretRetiresTheCachedToken(t *testing.T) {
	var mints atomic.Int32
	mint := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mints.Add(1)
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":3600}`))
	})
	keys := &rotatingApp{}
	keys.secret.Store("first")
	deps := providertest.Deps(providertest.NewMemStore())
	deps.SpotifyKeys = keys
	cfg := Config{AccountsURL: providertest.Upstream(t, mint), BaseURL: providertest.Upstream(t, providertest.Respond(http.StatusOK, brightsideBody))}
	p := New(cfg, deps)

	track := func(id string) {
		req := gossiprpc.Request{ChannelID: "2", TrackID: id}
		require.Empty(t, providertest.Call[gossiprpc.SpotifyTrackReply](t, p, "track", req).Error)
	}
	track("3n3Ppam7vgaVa1iaRUc9Lp")
	keys.secret.Store("second")
	track("0VjIjW4GlUZAMYd2vXMi3b")

	require.EqualValues(t, 2, mints.Load())
}
