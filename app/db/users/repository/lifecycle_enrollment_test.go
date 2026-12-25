// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/internal/domain/lifecycle"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"github.com/stretchr/testify/require"
)

func servingState(runtimeState string) lifecycle.State {
	return lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: runtimeState, AdmissionGeneration: 4, ChatRestriction: lifecycle.RestrictionNone, GrantHealth: lifecycle.GrantHealthy}
}

func TestLifecycleEnrollRetryBacksOffOnlyTheActiveGeneration(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		name       string
		state      lifecycle.State
		generation int64
		wantState  string
	}{
		{name: "active generation enters bounded recovery", state: servingState(lifecycle.Active), generation: 4, wantState: lifecycle.Recovering},
		{name: "stale generation is ignored", state: servingState(lifecycle.Active), generation: 3, wantState: lifecycle.Active},
		{name: "degraded channel keeps its retry delay", state: servingState(lifecycle.Degraded), generation: 4, wantState: lifecycle.Degraded},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.state
			changed, err := transitionLifecycle(&s, usersrpc.LifecycleRequest{Action: "enroll_retry", AdmissionGeneration: tc.generation}, now, onboardedAccount)
			require.NoError(t, err)
			require.Equal(t, tc.wantState != tc.state.RuntimeState, changed)
			require.Equal(t, tc.wantState, s.RuntimeState)
		})
	}
}

type accountProgress struct {
	runtimeState string
	serving      bool
	cleanup      bool
	incident     bool
	operation    bool
}

func progressOf(row *ent.User) accountProgress {
	s := row.Lifecycle
	return accountProgress{
		runtimeState: s.RuntimeState, serving: row.IsActive, cleanup: !s.NormalCleanupAt.IsZero(),
		incident: s.IncidentID != "", operation: s.OperationID != "",
	}
}

func TestLifecycleRecoveryStartsOnlyAfterOnboarding(t *testing.T) {
	registered := accountProgress{runtimeState: lifecycle.Active, serving: true}
	recovering := accountProgress{runtimeState: lifecycle.Recovering, operation: true}
	reconnecting := accountProgress{runtimeState: lifecycle.Recovering, operation: true, incident: true}
	for _, tc := range []struct {
		name         string
		stop, resume usersrpc.LifecycleAction
		onboarded    bool
		want         accountProgress
	}{
		{"restored grant before onboarding", "grant_missing", "grant_restored", false, registered},
		{"restored grant after onboarding", "grant_missing", "grant_restored", true, reconnecting},
		{"lifted ban before onboarding", "ban", "unban", false, registered},
		{"lifted ban after onboarding", "ban", "unban", true, reconnecting},
		{"expired timeout before onboarding", "timeout", "timeout_expired", false, registered},
		{"expired timeout after onboarding", "timeout", "timeout_expired", true, recovering},
		{"enabled again before onboarding", "disable", "enable", false, registered},
		{"enabled again after onboarding", "disable", "enable", true, recovering},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, repo := lifecycleSetup(t)
			ctx := t.Context()
			t.Cleanup(func() { repo.Close(context.Background()) })
			require.NoError(t, repo.Register(ctx, Registration{ID: 1001, Username: "mavey", DisplayName: "Mavey", Email: "mavey@example.com"}))
			require.NoError(t, repo.SetOnboarded(ctx, 1001, tc.onboarded))
			observed := time.Now().UTC().Add(-time.Minute)
			request := usersrpc.LifecycleRequest{
				UserID: 1001, AccountCreatedAt: client.User.GetX(ctx, 1001).CreatedAt.UnixMicro(), AdmissionGeneration: 1,
				Action: tc.stop, EventID: string(tc.stop), ObservedAt: observed, TimeoutUntil: observed.Add(time.Second),
			}
			stopped, err := repo.Lifecycle(ctx, request)
			require.NoError(t, err)
			require.False(t, stopped.State.AllowsRuntime())

			request.Action, request.EventID = tc.resume, string(tc.resume)
			request.AdmissionGeneration, request.ObservedAt = stopped.State.AdmissionGeneration, observed.Add(2*time.Second)
			_, err = repo.Lifecycle(ctx, request)
			require.NoError(t, err)
			require.Equal(t, tc.want, progressOf(client.User.GetX(ctx, 1001)))
		})
	}
}

func TestLifecycleMissingScopeNoticeGivesWayToABanNotice(t *testing.T) {
	now := time.Now().UTC()
	s := servingState(lifecycle.Degraded)

	changed, err := transitionLifecycle(&s, usersrpc.LifecycleRequest{Action: "scope_missing"}, now, onboardedAccount)
	require.NoError(t, err)
	require.True(t, changed)
	scopeIncident := s.IncidentID
	require.NotEmpty(t, scopeIncident)
	require.Equal(t, lifecycle.ReasonScopeMissing, s.IncidentReason)
	again, err := transitionLifecycle(&s, usersrpc.LifecycleRequest{Action: "scope_missing"}, now, onboardedAccount)
	require.NoError(t, err)
	require.False(t, again, "an open incident is not replaced by a second scope request")

	s.IncidentAnnounced = true
	_, err = transitionLifecycle(&s, usersrpc.LifecycleRequest{Action: "ban", EventID: "ban", ObservedAt: now}, now, onboardedAccount)
	require.NoError(t, err)
	type incident struct {
		reason       string
		replaced     bool
		announced    bool
		retractionOf string
	}
	got := incident{reason: s.IncidentReason, replaced: s.IncidentID != scopeIncident, announced: s.IncidentAnnounced, retractionOf: s.RetractionIncidentID}
	require.Equal(t, incident{reason: "bot_banned", replaced: true, retractionOf: scopeIncident}, got, "the owner hears about the ban, not only the scope")
}
