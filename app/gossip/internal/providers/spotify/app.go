// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package spotify

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

const checkUnavailable = "Spotify app validation unavailable"

func (p *api) checkApp(ctx context.Context, req gossiprpc.Request) gossiprpc.SpotifyExchangeReply {
	app := req.SpotifyApp
	if req.Code != "" || req.RedirectURI != "" {
		return gossiprpc.SpotifyExchangeReply{Error: "bad request"}
	}
	if app.ClientID == "" || app.ClientSecret == "" {
		return gossiprpc.SpotifyExchangeReply{Error: gossiprpc.SpotifyCodeInvalidClient}
	}
	scope := "checkapp:" + strings.TrimSpace(req.ChannelID)
	if err := p.admit(ctx, scope); err != nil {
		return gossiprpc.SpotifyExchangeReply{Error: checkUnavailable}
	}
	check := tokenRequest(url.Values{"grant_type": {"client_credentials"}})
	check.Headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(app.ClientID+":"+app.ClientSecret))
	_, err := p.postToken(ctx, check)
	p.holdOnThrottle(ctx, scope, err)
	return appCheckReply(err)
}

func invalidClient(upstream *core.UpstreamError) bool {
	return deadCredential(upstream.Status) && upstream.Message == gossiprpc.SpotifyCodeInvalidClient
}

func appCheckReply(err error) gossiprpc.SpotifyExchangeReply {
	if err == nil {
		return gossiprpc.SpotifyExchangeReply{AppAccepted: true}
	}
	var upstream *core.UpstreamError
	if !errors.As(err, &upstream) {
		return gossiprpc.SpotifyExchangeReply{Error: checkUnavailable}
	}
	switch {
	case invalidClient(upstream), upstream.Status == http.StatusUnauthorized, upstream.Status == http.StatusForbidden:
		return gossiprpc.SpotifyExchangeReply{Error: gossiprpc.SpotifyCodeInvalidClient}
	}
	return gossiprpc.SpotifyExchangeReply{Error: checkUnavailable}
}
