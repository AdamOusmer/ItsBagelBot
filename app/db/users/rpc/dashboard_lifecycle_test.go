// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"testing"

	"ItsBagelBot/internal/domain/lifecycle"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"github.com/stretchr/testify/require"
)

func TestDashboardChannelResumesOnceOnboarded(t *testing.T) {
	h := newConsentHarness(t, nil)
	dashboardLogin(t, h, "")
	signIn := usersrpc.GrantSaveRequest{BroadcasterUserID: consentOwnerID, AccessToken: "grant-token"}
	leftOpen := usersrpc.OnboardedSetRequest{BroadcasterUserID: consentOwnerID}
	stored := usersrpc.OnboardedSetRequest{BroadcasterUserID: consentOwnerID, Onboarded: true}

	for _, tc := range []struct {
		name, start string
		onboarded   bool
		verb        string
		request     any
		want        string
	}{
		{"parked, sign-in before onboarding", lifecycle.Degraded, false, "grant_save", signIn, lifecycle.Degraded},
		{"parked, onboarding left open", lifecycle.Degraded, false, "onboarded_set", leftOpen, lifecycle.Degraded},
		{"parked, onboarding stored", lifecycle.Degraded, false, "onboarded_set", stored, lifecycle.Recovering},
		{"dormant, sign-in before onboarding", lifecycle.Dormant, false, "grant_save", signIn, lifecycle.Dormant},
		{"dormant, onboarding left open", lifecycle.Dormant, false, "onboarded_set", leftOpen, lifecycle.Dormant},
		{"dormant, onboarding stored", lifecycle.Dormant, false, "onboarded_set", stored, lifecycle.Recovering},
		{"dormant, sign-in after onboarding", lifecycle.Dormant, true, "grant_save", signIn, lifecycle.Dormant},
		{"active, onboarding stored", lifecycle.Active, false, "onboarded_set", stored, lifecycle.Active},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := lifecycle.State{
				Version: 1, DesiredEnabled: true, RuntimeState: tc.start, AdmissionGeneration: 4,
				ChatRestriction: lifecycle.RestrictionNone, GrantHealth: lifecycle.GrantHealthy,
			}
			h.client.User.UpdateOneID(1001).SetOnboarded(tc.onboarded).SetLifecycle(&state).SetLifecycleState(tc.start).ExecX(t.Context())

			reply := call[usersrpc.ConsentWriteReply](t, h, dashboardPrefix+"."+tc.verb, tc.request)
			require.True(t, reply.OK, "%+v", reply.Refusal)
			require.Equal(t, tc.want, h.client.User.GetX(t.Context(), 1001).Lifecycle.RuntimeState)
		})
	}
}
