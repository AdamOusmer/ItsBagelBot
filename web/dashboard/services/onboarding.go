// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

type OAuthError string

const (
	OAuthInvalidRequest    OAuthError = usersrpc.OAuthErrorInvalidRequest
	OAuthInvalidGrant      OAuthError = usersrpc.OAuthErrorInvalidGrant
	OAuthInvalidClient     OAuthError = usersrpc.OAuthErrorInvalidClient
	OAuthUnsupportedGrant  OAuthError = "unsupported_grant_type"
	OAuthServerError       OAuthError = "server_error"
	deviceTokenType                   = "Bearer"
	deviceCreateCodeVerb              = "create_code"
	deviceExchangeVerb                = "exchange"
	deviceRefreshVerb                 = "refresh"
	deviceListVerb                    = "list"
	deviceRevokeVerb                  = "revoke"
	deviceRevokeAllVerb               = "revoke_all"
	DeviceRevokeReasonUser            = "user"
)

type DeviceTokens struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	GrantID      string `json:"grant_id"`
	DeviceID     string `json:"device_id"`
}

type TokenOutcome struct {
	Tokens DeviceTokens
	Error  OAuthError
}

func (o TokenOutcome) OK() bool { return o.Error == "" }

type DeviceGrantView struct {
	GrantID    string  `json:"grantId"`
	DeviceID   string  `json:"deviceId"`
	DeviceName string  `json:"deviceName"`
	Platform   string  `json:"platform"`
	CreatedAt  string  `json:"createdAt"`
	LastUsedAt *string `json:"lastUsedAt"`
	ExpiresAt  string  `json:"expiresAt"`
}

func (s *Services) deviceSubject(verb string) string {
	return s.Config.Subjects.DashboardDevice + "." + verb
}

func (s *Services) DeviceCodeCreate(ctx context.Context, req usersrpc.DeviceCreateCodeRequest) (string, error) {
	reply, err := rpc.Request[usersrpc.DeviceCreateCodeReply](ctx, s.RPC, rpc.Call{Subject: s.deviceSubject(deviceCreateCodeVerb), Body: req, Timeout: rpc.WriteTimeout})
	return reply.Code, err
}

func tokenOutcome(reply usersrpc.DeviceTokenReply) TokenOutcome {
	if reply.AccessToken != "" {
		return TokenOutcome{Tokens: DeviceTokens{
			AccessToken: reply.AccessToken, TokenType: deviceTokenType, ExpiresIn: reply.ExpiresIn,
			RefreshToken: reply.RefreshToken, GrantID: reply.GrantID, DeviceID: reply.DeviceID,
		}}
	}
	switch OAuthError(reply.OAuthError) {
	case OAuthInvalidGrant, OAuthInvalidRequest:
		return TokenOutcome{Error: OAuthError(reply.OAuthError)}
	}
	return TokenOutcome{Error: OAuthServerError}
}

func (s *Services) deviceTokens(ctx context.Context, verb string, req any) TokenOutcome {
	reply, err := rpc.Reply[usersrpc.DeviceTokenReply](ctx, s.RPC, rpc.Call{Subject: s.deviceSubject(verb), Body: req, Timeout: rpc.WriteTimeout})
	if err != nil {
		return TokenOutcome{Error: OAuthServerError}
	}
	return tokenOutcome(reply)
}

func (s *Services) DeviceCodeExchange(ctx context.Context, req usersrpc.DeviceExchangeRequest) TokenOutcome {
	return s.deviceTokens(ctx, deviceExchangeVerb, req)
}

func (s *Services) DeviceTokenRefresh(ctx context.Context, refreshToken string) TokenOutcome {
	return s.deviceTokens(ctx, deviceRefreshVerb, usersrpc.DeviceRefreshRequest{RefreshToken: refreshToken})
}

func (s *Services) DeviceGrantList(ctx context.Context, userID twitchID) ([]DeviceGrantView, error) {
	reply, err := rpc.Request[usersrpc.DeviceListReply](ctx, s.RPC, rpc.Call{Subject: s.deviceSubject(deviceListVerb), Body: usersrpc.DeviceListRequest{UserID: userID}, Timeout: rpc.WriteTimeout})
	views := make([]DeviceGrantView, 0, len(reply.Grants))
	for _, grant := range reply.Grants {
		view := DeviceGrantView{
			GrantID: grant.GrantID, DeviceID: grant.DeviceID, DeviceName: grant.DeviceName, Platform: grant.Platform,
			CreatedAt: grant.CreatedAt.Format(time.RFC3339Nano), ExpiresAt: grant.ExpiresAt.Format(time.RFC3339Nano),
		}
		if grant.LastUsedAt != nil {
			used := grant.LastUsedAt.Format(time.RFC3339Nano)
			view.LastUsedAt = &used
		}
		views = append(views, view)
	}
	return views, err
}

func (s *Services) DeviceGrantRevoke(ctx context.Context, userID, grantID string) error {
	_, err := rpc.Request[usersrpc.DeviceRevokeReply](ctx, s.RPC, rpc.Call{Subject: s.deviceSubject(deviceRevokeVerb), Body: usersrpc.DeviceRevokeRequest{UserID: userID, GrantID: grantID}, Timeout: rpc.WriteTimeout})
	return err
}

func (s *Services) DeviceGrantRevokeAll(ctx context.Context, userID, reason string) error {
	_, err := rpc.Request[usersrpc.DeviceRevokeAllReply](ctx, s.RPC, rpc.Call{Subject: s.deviceSubject(deviceRevokeAllVerb), Body: usersrpc.DeviceRevokeAllRequest{UserID: userID, Reason: reason}, Timeout: rpc.WriteTimeout})
	return err
}
