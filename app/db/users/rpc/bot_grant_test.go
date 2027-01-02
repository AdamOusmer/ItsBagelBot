// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"context"
	"testing"

	"ItsBagelBot/app/db/users/repository"
	"ItsBagelBot/app/db/users/rpc"
	"ItsBagelBot/internal/adminauth"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type recordingRevoker struct{ revoked []string }

func (r *recordingRevoker) Revoke(_ context.Context, token string) error {
	r.revoked = append(r.revoked, token)
	return nil
}

func dashboardSignIn(t *testing.T, h harness, userID string) {
	t.Helper()
	profile := usersrpc.UpsertUserRequest{UserID: userID, Username: "channel" + userID}
	require.True(t, call[usersrpc.ConsentWriteReply](t, h, dashboardPrefix+".upsert_user", profile).OK)
	grant := usersrpc.GrantSaveRequest{
		BroadcasterUserID: userID, AccessToken: "sign-in-access", RefreshToken: "sign-in-refresh", Scopes: []string{"channel:bot"},
	}
	reply := call[usersrpc.ConsentWriteReply](t, h, dashboardPrefix+".grant_save", grant)
	require.True(t, reply.OK, "%+v", reply.Refusal)
}

func storedGrant(t *testing.T, h harness, userID string) usersrpc.TokensReply {
	t.Helper()
	return call[usersrpc.TokensReply](t, h, tokensPrefix+".get", usersrpc.TokensRequest{UserID: userID})
}

func newGrantHarness(t *testing.T) harness {
	t.Helper()
	h := newHarness(t)
	h.staff(staffFixture{ownerActor, adminauth.Owner, true})
	wiring := rpc.Wiring{RPCWiring: bus.RPCWiring{NC: h.nc, Log: zap.NewNop()}, Repo: h.repo}
	require.NoError(t, rpc.SubscribeDashboard(wiring, dashboardPrefix))
	require.NoError(t, rpc.SubscribeTokens(wiring, tokensPrefix))
	return h
}

func TestBotGrantSurvivesDashboardAndStaffWrites(t *testing.T) {
	h := newGrantHarness(t)
	revoker := &recordingRevoker{}
	h.repo.SetTokenRevoker(revoker)

	dashboardSignIn(t, h, botAccount)
	require.Equal(t, domainrpc.CodeNotFound, storedGrant(t, h, botAccount).Code)

	operating := usersrpc.TokensRequest{UserID: botAccount, AccessToken: "bot-access", RefreshToken: "bot-refresh", Scopes: []string{"user:bot"}}
	require.Empty(t, call[usersrpc.TokensReply](t, h, tokensPrefix+".save", operating).Error)
	want := usersrpc.TokensReply{AccessToken: operating.AccessToken, RefreshToken: operating.RefreshToken, Scopes: operating.Scopes}
	require.NoError(t, h.repo.CreateDelegation(t.Context(), repository.DelegationLink{
		Token: "invite", OwnerID: 1061740761, OwnerLogin: "itsbagelbot", Sections: []string{"overlays"},
	}))

	dashboardSignIn(t, h, botAccount)
	require.Equal(t, want, storedGrant(t, h, botAccount))

	staffWrite := usersrpc.AdminRequest{UserID: botAccount, AccessToken: "other-access", RefreshToken: "other-refresh"}
	refusals := map[string]func() domainrpc.Code{
		"delete_self": func() domainrpc.Code {
			req := usersrpc.DeleteSelfRequest{UserID: botAccount}
			return call[usersrpc.ConsentWriteReply](t, h, dashboardPrefix+".delete_self", req).Code
		},
	}
	for _, verb := range []string{"token_set", "token_clear", "reset", "delete"} {
		refusals[verb] = func() domainrpc.Code { return h.admin(t, verb, ownerActor, staffWrite).Code }
	}
	for name, attempt := range refusals {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, domainrpc.CodeForbidden, attempt())
			require.Equal(t, want, storedGrant(t, h, botAccount))
		})
	}
	require.Empty(t, revoker.revoked)
	require.Equal(t, 1, h.client.Delegation.Query().CountX(t.Context()))
}

func TestStreamerGrantIsSavedAndDeletedWithTheAccount(t *testing.T) {
	h := newGrantHarness(t)
	dashboardSignIn(t, h, consentOwnerID)
	want := usersrpc.TokensReply{AccessToken: "sign-in-access", RefreshToken: "sign-in-refresh", Scopes: []string{"channel:bot"}}
	require.Equal(t, want, storedGrant(t, h, consentOwnerID))

	reply := call[usersrpc.ConsentWriteReply](t, h, dashboardPrefix+".delete_self", usersrpc.DeleteSelfRequest{UserID: consentOwnerID})
	require.True(t, reply.OK, "%+v", reply.Refusal)
	require.Equal(t, domainrpc.CodeNotFound, storedGrant(t, h, consentOwnerID).Code)
}
