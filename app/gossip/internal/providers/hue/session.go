// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/lights"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/monitor"

	"go.uber.org/zap"
	"golang.org/x/sync/semaphore"
)

const (
	tokenExpirySkew = time.Minute
	minTokenTTL     = 30 * time.Second

	bridgeConcurrency = 3
)

type session struct {
	api         *api
	bridge      *semaphore.Weighted
	broadcaster string
	creds       core.HueCredentials
	connection  connection
	bearer      string
}

func (p *api) openSession(ctx context.Context, broadcaster string) (lights.Session, string) {
	return p.open(ctx, broadcaster)
}

func (p *api) open(ctx context.Context, broadcaster string) (session, string) {
	if broadcaster == "" {
		return session{}, "missing channel"
	}
	creds, err := p.keys.Credentials(ctx, broadcaster)
	if err != nil {
		p.warn(ctx, "hue credential resolve failed", broadcaster, err)
		return session{}, "could not read your Hue connection"
	}
	if creds.RefreshToken == "" || creds.AppKey == "" {
		return session{}, gossiprpc.HueNoAccount
	}
	s := session{
		api: p, bridge: semaphore.NewWeighted(bridgeConcurrency),
		broadcaster: broadcaster, creds: creds, connection: connectionOf(broadcaster, creds),
	}
	if s.bearer, err = s.accessToken(ctx); err != nil {
		p.warn(ctx, "hue token refresh failed", broadcaster, err)
		return session{}, explainRefresh(err)
	}
	return s, ""
}

type connection string

// Hue rotates the refresh token on every refresh, so caches key on the bridge's app key.
func connectionOf(broadcaster string, creds core.HueCredentials) connection {
	sum := sha256.Sum256([]byte(creds.AppKey))
	return connection(broadcaster + ":" + hex.EncodeToString(sum[:16]))
}

func (c connection) key(kind string) string { return core.Key(providerName, kind, string(c)) }

func (c connection) tokenKey() string { return c.key("token") }

func tokenTTL(expiresIn int) time.Duration {
	return max((time.Duration(expiresIn)*time.Second-tokenExpirySkew)/2, minTokenTTL)
}

func (s session) accessToken(ctx context.Context) (string, error) {
	b, err := core.CachedBytes(ctx, s.api.cache, s.connection.tokenKey(), nil, func(ctx context.Context) ([]byte, time.Duration, error) {
		tok, err := s.refresh(ctx)
		return []byte(tok.AccessToken), tokenTTL(tok.ExpiresIn), err
	})
	return string(b), err
}

func (s session) refresh(ctx context.Context) (tokenResponse, error) {
	log := monitor.TxnLogger(ctx, s.api.log).With(zap.String("broadcaster", s.broadcaster))
	used := s.creds.RefreshToken
	tok, err := s.api.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {used}})
	if grantRefused(err) {
		if markErr := s.api.keys.MarkDead(ctx, s.broadcaster, used); markErr != nil {
			log.Warn("hue grant is refused; could not record it in custody", zap.Error(markErr))
		}
	}
	if err != nil {
		return tok, err
	}
	if tok.RefreshToken == "" || tok.RefreshToken == used {
		return tok, nil
	}
	if err := s.api.keys.Rotate(ctx, s.broadcaster, used, tok.RefreshToken); err != nil {
		log.Error("hue rotated a refresh token; custody write-back failed, the broadcaster must reconnect once this access token expires", zap.Error(err))
	}
	return tok, nil
}

func grantRefused(err error) bool {
	var ue *core.UpstreamError
	if !errors.As(err, &ue) || ue.Message == "invalid_client" {
		return false
	}
	return ue.Status == http.StatusBadRequest || ue.Status == http.StatusUnauthorized
}

func explainRefresh(err error) string {
	if grantRefused(err) {
		return gossiprpc.HueReconnect
	}
	return unreachable
}
