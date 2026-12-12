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
	broadcaster := strings.TrimSpace(req.ChannelID)
	if req.Code != "" || req.RedirectURI != "" {
		return gossiprpc.SpotifyExchangeReply{Error: "bad request"}
	}
	if app.ClientID == "" || app.ClientSecret == "" {
		return gossiprpc.SpotifyExchangeReply{Error: gossiprpc.SpotifyCodeInvalidClient}
	}
	if err := p.admit(ctx, broadcaster); err != nil {
		return gossiprpc.SpotifyExchangeReply{Error: checkUnavailable}
	}
	check := tokenRequest(url.Values{"grant_type": {"client_credentials"}})
	check.Headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(app.ClientID+":"+app.ClientSecret))
	check.DecodeError = func(upstream *core.UpstreamError, _ []byte) error { return upstream }
	_, err := p.postToken(ctx, check)
	p.holdOnThrottle(ctx, broadcaster, err)
	return appCheckReply(err)
}

func appCheckReply(err error) gossiprpc.SpotifyExchangeReply {
	if err == nil {
		return gossiprpc.SpotifyExchangeReply{AppAccepted: true}
	}
	var upstream *core.UpstreamError
	if !errors.As(err, &upstream) {
		return gossiprpc.SpotifyExchangeReply{Error: checkUnavailable}
	}
	switch upstream.Status {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		return gossiprpc.SpotifyExchangeReply{Error: gossiprpc.SpotifyCodeInvalidClient}
	}
	return gossiprpc.SpotifyExchangeReply{Error: checkUnavailable}
}
