// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"testing"

	"ItsBagelBot/internal/domain/lifecycle"
	"ItsBagelBot/internal/valkeytest"
	"ItsBagelBot/internal/watchtime"

	"github.com/stretchr/testify/require"
)

func TestAdmissionTracksOwnerRestrictionsWithoutLoadingSettings(t *testing.T) {
	f := newLiveFixture(t)
	t.Cleanup(func() {
		f.client.Do(f.ctx, f.client.B().Del().Key("settings:"+f.member(), watchtime.AdmissionKey(f.user)).Build())
	})
	state := runtimeState(lifecycle.Active, 2)
	owner := UserProjection{Status: "paid", AccountCreatedAt: 192, Lifecycle: &state, Locale: "fr", IsActive: true, CommandsPageHidden: true, CreatorCode: "bagel", Alpha: true}
	for i, banned := range []bool{false, true, false} {
		owner.StateRevision = int64(i + 1)
		owner.Banned = banned
		require.NoError(t, f.store.SetUser(f.ctx, f.user, owner))
		got, found, err := f.store.GetAdmission(f.ctx, f.user)
		require.NoError(t, err)
		require.True(t, found)
		want := User{Status: owner.Status, Banned: banned, AccountCreatedAt: owner.AccountCreatedAt, Lifecycle: &state}
		require.Equal(t, want, got)
		full, ok, err := f.store.GetUserRuntime(f.ctx, f.user)
		require.NoError(t, err)
		require.True(t, ok)
		want.Locale, want.IsActive, want.CommandsPageHidden = owner.Locale, owner.IsActive, owner.CommandsPageHidden
		want.CreatorCode, want.Alpha = owner.CreatorCode, owner.Alpha
		require.Equal(t, want, full)
	}
}

func TestProjectionOnlyWarmsMissingSectionsForCurrentActiveAccounts(t *testing.T) {
	f := newLiveFixture(t)
	t.Cleanup(func() {
		f.client.Do(f.ctx, f.client.B().Del().Key("settings:"+f.member(), watchtime.AdmissionKey(f.user)).Build())
	})
	active := runtimeState(lifecycle.Active, 1)
	dormant := runtimeState(lifecycle.Dormant, 2)
	for _, tc := range []struct {
		name     string
		state    *lifecycle.State
		banned   bool
		revision int64
		want     UserWriteResult
	}{
		{"legacy", nil, false, 1, UserWriteResult{Applied: true}},
		{"dormant", &dormant, false, 2, UserWriteResult{Applied: true}},
		{"banned", &active, true, 3, UserWriteResult{Applied: true}},
		{"stale", &active, false, 2, UserWriteResult{}},
		{"active", &active, false, 4, UserWriteResult{Applied: true, NeedsHydration: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := UserProjection{Status: "paid", IsActive: true, AccountCreatedAt: 192, StateRevision: tc.revision, Lifecycle: tc.state, Banned: tc.banned}
			result, err := f.store.WriteUserProjection(f.ctx, f.user, u, DefaultTTL)
			require.NoError(t, err)
			require.Equal(t, tc.want, result)
		})
	}
}

func TestProjectionRejectsIncompleteWriteResult(t *testing.T) {
	store, server := newTestStore(t)
	server.Handle("EVAL", func(*valkeytest.Server, valkeytest.Args) valkeytest.Reply {
		return valkeytest.Array([]valkeytest.Reply{valkeytest.Int(1)})
	})
	result, err := store.WriteUserProjection(t.Context(), 7, UserProjection{Status: "free"}, DefaultTTL)
	require.ErrorContains(t, err, "malformed user projection")
	require.False(t, result.Applied)
}
