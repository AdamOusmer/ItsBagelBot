// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
)

const (
	tokenPath    = "/v2/oauth2/token"
	linkPath     = "/route/api/0/config"
	registerPath = "/route/api"
	deviceName   = "itsbagelbot"
)

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func (p *api) token(ctx context.Context, form url.Values) (tokenResponse, error) {
	basic := base64.StdEncoding.EncodeToString([]byte(p.cfg.ClientID + ":" + p.cfg.ClientSecret))
	var tok tokenResponse
	err := p.http.Do(ctx, core.Request{
		NoRedirects: true,
		Method:      http.MethodPost,
		Path:        tokenPath,
		Headers: map[string]string{
			"Content-Type":  "application/x-www-form-urlencoded",
			"Authorization": "Basic " + basic,
		},
		Body: []byte(form.Encode()),
	}, &tok)
	if err == nil && tok.AccessToken == "" {
		err = errors.New("hue token reply has no access token")
	}
	return tok, err
}

func (p *api) exchange(ctx context.Context, req gossiprpc.Request) any {
	broadcaster, code := strings.TrimSpace(req.ChannelID), strings.TrimSpace(req.Code)
	if broadcaster == "" || code == "" {
		return gossiprpc.HueExchangeReply{Error: "missing channel or code"}
	}
	tok, err := p.token(ctx, url.Values{"grant_type": {"authorization_code"}, "code": {code}})
	if err == nil && tok.RefreshToken == "" {
		err = errors.New("hue token reply has no refresh token")
	}
	if err != nil {
		p.warn(ctx, "hue code exchange failed", broadcaster, err)
		return gossiprpc.HueExchangeReply{Error: gossiprpc.HueCodeSignIn}
	}
	appKey, err := p.registerOnBridge(ctx, broadcaster, tok.AccessToken)
	if err != nil {
		p.warn(ctx, "hue bridge registration failed", broadcaster, err)
		return gossiprpc.HueExchangeReply{Error: gossiprpc.HueCodeBridge}
	}
	core.StoreCachedBytes(ctx, p.cache, core.BytesEntry{
		Key: connectionOf(broadcaster, core.HueCredentials{AppKey: appKey}).tokenKey(), Value: []byte(tok.AccessToken), TTL: tokenTTL(tok.ExpiresIn),
	})
	return gossiprpc.HueExchangeReply{RefreshToken: tok.RefreshToken, AppKey: appKey}
}

type registration struct {
	Success struct {
		Username string `json:"username"`
	} `json:"success"`
	Error struct {
		Description string `json:"description"`
	} `json:"error"`
}

func (p *api) registerOnBridge(ctx context.Context, broadcaster, bearer string) (string, error) {
	link := core.Request{Method: http.MethodPut, Path: linkPath, Headers: bearerHeader(bearer), Body: []byte(`{"linkbutton":true}`)}
	if err := p.route(ctx, link, nil); err != nil {
		return "", err
	}
	body, err := codec.Marshal(map[string]string{"devicetype": deviceName + "#" + broadcaster})
	if err != nil {
		return "", err
	}
	var results []registration
	if err := p.route(ctx, core.Request{Method: http.MethodPost, Path: registerPath, Headers: bearerHeader(bearer), Body: body}, &results); err != nil {
		return "", err
	}
	if len(results) == 0 || results[0].Success.Username == "" {
		return "", registrationRefused(results)
	}
	return results[0].Success.Username, nil
}

func registrationRefused(results []registration) error {
	if len(results) == 0 {
		return errors.New("hue bridge returned no registration")
	}
	return errors.New("hue bridge refused the registration: " + results[0].Error.Description)
}

func bearerHeader(bearer string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + bearer}
}
