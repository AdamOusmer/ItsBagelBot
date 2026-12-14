// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"testing"

	"ItsBagelBot/internal/domain/lifecycle"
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
