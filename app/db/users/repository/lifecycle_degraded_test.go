package repository

import (
	"ItsBagelBot/internal/domain/lifecycle"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDegradedChannelRetriesThreeTimesThenWaitsForAGrant(t *testing.T) {
	now := time.Now().UTC()
	s := lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Degraded, AdmissionGeneration: 4, ChatRestriction: lifecycle.RestrictionNone, GrantHealth: lifecycle.GrantHealthy, NextAttemptAt: now}
	step := func(action usersrpc.LifecycleAction, at time.Time) bool {
		changed, err := transitionLifecycle(&s, usersrpc.LifecycleRequest{Action: action, OperationID: s.OperationID, AdmissionGeneration: s.AdmissionGeneration}, at, onboardedAccount)
		require.NoError(t, err)
		return changed
	}
	retries := 0
	for !s.NextAttemptAt.IsZero() && retries < 10 {
		require.True(t, step("degraded_retry", s.NextAttemptAt))
		s.Attempts = lifecycle.MaxRecoveryAttempts
		require.True(t, step("recovery_failed", s.NextAttemptAt))
		retries++
	}
	resumed := step("grant_saved", now)
	require.Equal(t, []any{3, true, lifecycle.Recovering, 0}, []any{retries, resumed, s.RuntimeState, s.DegradedRetries})
}

func TestGrantSavedLeavesAScheduledRetryAlone(t *testing.T) {
	now := time.Now().UTC()
	s := lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Degraded, AdmissionGeneration: 4, ChatRestriction: lifecycle.RestrictionNone, GrantHealth: lifecycle.GrantHealthy, NextAttemptAt: now.Add(time.Hour)}
	changed, err := transitionLifecycle(&s, usersrpc.LifecycleRequest{Action: "grant_saved"}, now, onboardedAccount)
	require.NoError(t, err)
	require.Equal(t, []any{false, lifecycle.Degraded}, []any{changed, s.RuntimeState})
}

func TestDegradedChannelStaysParkedUntilOnboarding(t *testing.T) {
	for _, tc := range []struct {
		name        string
		action      usersrpc.LifecycleAction
		nextAttempt time.Time
	}{
		{name: "saved grant", action: usersrpc.LifecycleGrantSaved},
		{name: "scheduled retry", action: usersrpc.LifecycleDegradedRetry, nextAttempt: time.Now().UTC().Add(-time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, repo := lifecycleSetup(t)
			ctx := t.Context()
			t.Cleanup(func() { repo.Close(context.Background()) })
			require.NoError(t, repo.Register(ctx, Registration{ID: 1001, Username: "mavey", DisplayName: "Mavey", Email: "mavey@example.com"}))
			state := servingState(lifecycle.Degraded)
			state.NextAttemptAt = tc.nextAttempt
			client.User.UpdateOneID(1001).SetLifecycle(&state).SetLifecycleState(state.RuntimeState).ExecX(ctx)

			created := client.User.GetX(ctx, 1001).CreatedAt.UnixMicro()
			_, err := repo.Lifecycle(ctx, usersrpc.LifecycleRequest{UserID: 1001, AccountCreatedAt: created, Action: tc.action})
			require.NoError(t, err)
			require.Equal(t, servingState(lifecycle.Degraded), *client.User.GetX(ctx, 1001).Lifecycle)
		})
	}
}

func TestLifecycleBlockedDegradedRetryLeavesTheDueIndex(t *testing.T) {
	now := time.Now().UTC()
	s := lifecycle.State{Version: 1, DesiredEnabled: true, RuntimeState: lifecycle.Degraded, AdmissionGeneration: 4, ChatRestriction: lifecycle.RestrictionNone, GrantHealth: lifecycle.GrantHealthy, NextAttemptAt: now}
	changed, err := transitionLifecycle(&s, usersrpc.LifecycleRequest{Action: "degraded_retry"}, now, accountStanding{serviceBanned: true, onboarded: true})
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, lifecycle.Degraded, s.RuntimeState)
	require.True(t, s.NextAttemptAt.After(now), "a service-banned account must not stay due every tick")
}
