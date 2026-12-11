// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"testing"

	"ItsBagelBot/internal/domain/rpc"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/dashboard/services"
	"ItsBagelBot/web/dashboard/tests"
)

type exchanged struct {
	err                 services.OAuthError
	tokenType, deviceID string
	expiresIn           int64
}

func TestDeviceCodeExchangeOutcomes(t *testing.T) {
	outage := exchanged{err: services.OAuthServerError}
	cases := []struct {
		name  string
		reply usersrpc.DeviceTokenReply
		want  exchanged
	}{
		{"tokens", usersrpc.DeviceTokenReply{AccessToken: "v1.p.s", ExpiresIn: 900, RefreshToken: "bbr_x", GrantID: "g", DeviceID: "d"}, exchanged{tokenType: "Bearer", deviceID: "d", expiresIn: 900}},
		{"invalid grant", usersrpc.DeviceTokenReply{OAuthError: "invalid_grant"}, exchanged{err: services.OAuthInvalidGrant}},
		{"invalid request", usersrpc.DeviceTokenReply{OAuthError: "invalid_request"}, exchanged{err: services.OAuthInvalidRequest}},
		{"refusal without oauth_error is an outage", usersrpc.DeviceTokenReply{Refusal: rpc.Refused(rpc.CodeInternal, "no signing key")}, outage},
		{"unknown oauth_error is an outage", usersrpc.DeviceTokenReply{OAuthError: "invalid_client"}, outage},
	}
	for _, c := range cases {
		g := tests.NewRig(t, nil)
		answerJSON(t, g, g.Svc.Config.Subjects.DashboardDevice+".exchange", c.reply)
		outcome := g.Svc.DeviceCodeExchange(g.Client.Context(), usersrpc.DeviceExchangeRequest{})
		got := exchanged{err: outcome.Error, tokenType: outcome.Tokens.TokenType, deviceID: outcome.Tokens.DeviceID, expiresIn: outcome.Tokens.ExpiresIn}
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
