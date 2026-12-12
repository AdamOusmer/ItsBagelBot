// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"net/http"
	"testing"

	"ItsBagelBot/app/gossip/internal/providertest"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"github.com/stretchr/testify/assert"
)

func TestAppGrantChecksCredentialsWithoutReturningAToken(t *testing.T) {
	ok := gossiprpc.SpotifyExchangeReply{AppAccepted: true}
	refused := gossiprpc.SpotifyExchangeReply{Error: "invalid_client"}
	unavailable := gossiprpc.SpotifyExchangeReply{Error: checkUnavailable}
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   gossiprpc.SpotifyExchangeReply
	}{
		{"accepted", 200, `{"access_token":"private","refresh_token":"secret"}`, ok},
		{"invalid client", 400, `{"error":"invalid_client","error_description":"Invalid client secret"}`, refused},
		{"unsupported grant", 400, `{"error":"unsupported_grant_type"}`, unavailable},
		{"malformed failure", 400, "{", unavailable},
		{"unauthorized", 401, "", refused},
		{"forbidden", 403, "", refused},
		{"empty token", 200, "{}", unavailable},
		{"broken JSON", 200, "{", unavailable},
		{"throttled", 429, `{"error":"do not echo this"}`, unavailable},
		{"unavailable", 503, "", unavailable},
		{"redirect", 307, "", unavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var log pathLog
			upstream := log.wrap(func(w http.ResponseWriter, r *http.Request) {
				assertAppGrant(t, r)
				w.Header().Set("Location", "/redirect")
				providertest.Respond(tc.status, tc.body)(w, r)
			})
			p := newTestProvider(t, nil, http.NotFoundHandler(), upstream)
			req := gossiprpc.Request{ChannelID: "2", SpotifyApp: &gossiprpc.SpotifyApp{ClientID: "app", ClientSecret: "secret"}}
			got := providertest.Call[gossiprpc.SpotifyExchangeReply](t, p, "exchange", req)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, []string{"/api/token"}, log.seen())
		})
	}
}

func assertAppGrant(t *testing.T, r *http.Request) {
	t.Helper()
	id, secret, ok := r.BasicAuth()
	if !ok || id+":"+secret != "app:secret" {
		t.Error("missing app credentials")
	}
	assert.Equal(t, http.MethodPost, r.Method)
	assert.NoError(t, r.ParseForm())
	assert.Equal(t, "grant_type=client_credentials", r.PostForm.Encode())
}

func TestAppGrantHonorsThrottleAndRejectsMixedGrants(t *testing.T) {
	accounts := providertest.NewSequence(t,
		providertest.Reply{Status: http.StatusTooManyRequests},
		providertest.Reply{Body: `{"access_token":"live","expires_in":3600}`})
	api := providertest.Respond(200, `{"queue":[{"id":"existing","name":"Existing track"}]}`)
	p := newTestProvider(t, fakeKeys{key: "rt-1"}, api, accounts)
	req := gossiprpc.Request{ChannelID: "2", SpotifyApp: &gossiprpc.SpotifyApp{ClientID: "app", ClientSecret: "secret"}}
	for _, code := range []string{"mixed", "", ""} {
		req.Code = code
		reply := providertest.Call[gossiprpc.SpotifyExchangeReply](t, p, "exchange", req)
		assert.NotEmpty(t, reply.Error)
	}
	assert.Equal(t, 1, accounts.Hits())
	queue := providertest.Call[gossiprpc.SpotifyQueueReply](t, p, "playerqueue", gossiprpc.Request{ChannelID: req.ChannelID})
	assert.Empty(t, queue.Error)
	assert.Len(t, queue.UpNext, 1)
}
