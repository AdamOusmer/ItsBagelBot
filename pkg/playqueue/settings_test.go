// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package playqueue_test

import (
	"strings"
	"testing"
	"time"

	"ItsBagelBot/pkg/playqueue"

	"github.com/stretchr/testify/require"
)

func settings(t *testing.T, raw string) playqueue.Settings {
	t.Helper()
	s, err := playqueue.ParseSettings([]byte(raw))
	require.NoError(t, err)
	return s
}

func TestSettingsReadDashboardText(t *testing.T) {
	s := settings(t, `{"partySize":"4","maxSize":" 20 ","maxGames":"","restMinutes":"nope","followDays":-3,"blocked":[{"id":"7","n":"kai"}]}`)
	require.Equal(t, 4, s.Party())
	require.Equal(t, playqueue.Limits{Size: 20}, s.Limits())
	require.Zero(t, s.FollowDays)
	require.True(t, s.Blocks("7"))
	require.False(t, s.Blocks("8"))
}

func TestPartySizeStaysPlayable(t *testing.T) {
	for raw, want := range map[string]int{`{}`: 1, `{"partySize":"0"}`: 1, `{"partySize":"100"}`: 100, `{"partySize":"5000"}`: playqueue.MaxParty} {
		require.Equal(t, want, settings(t, raw).Party(), raw)
	}
}

func TestAccessLadder(t *testing.T) {
	standings := []playqueue.Standing{playqueue.Viewer, playqueue.Follower, playqueue.Subscriber, playqueue.VIP, playqueue.Moderator}
	for access, first := range map[playqueue.Access]int{
		playqueue.AccessEveryone: 0, playqueue.AccessFollowers: 1, playqueue.AccessSubs: 2, playqueue.AccessVIPs: 3, playqueue.AccessMods: 4,
	} {
		for i, standing := range standings {
			require.Equal(t, i >= first, access.Allows(standing), "%s %d", access, standing)
		}
	}
}

func TestOpeningOverridesTheSavedAccess(t *testing.T) {
	s := settings(t, `{"access":"sub"}`)
	require.Equal(t, playqueue.AccessSubs, s.EffectiveAccess(""))
	require.Equal(t, playqueue.AccessEveryone, s.EffectiveAccess(playqueue.AccessEveryone))
	require.Equal(t, playqueue.AccessEveryone, settings(t, `{"access":"typo"}`).EffectiveAccess("typo"))
}

func TestPrioritySeats(t *testing.T) {
	cases := map[string][5]int{
		`{}`:                       {4, 4, 4, 4, 4},
		`{"priority":"off"}`:       {4, 4, 4, 4, 4},
		`{"priority":"together"}`:  {4, 4, 2, 2, 2},
		`{"priority":"ranked"}`:    {4, 4, 2, 1, 0},
		`{"priority":"followers"}`: {4, 3, 2, 1, 0},
	}
	for raw, tiers := range cases {
		s := settings(t, raw)
		for standing, tier := range tiers {
			require.Equal(t, tier, s.Seat(playqueue.Standing(standing)).Tier, "%s %d", raw, standing)
		}
	}
}

func TestWait(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000)
	cases := []struct {
		name     string
		config   string
		progress playqueue.Progress
		want     time.Duration
		known    bool
	}{
		{"no game length", `{}`, playqueue.Progress{Position: 3, Now: now}, 0, false},
		{"random order has no turn", `{"gameMinutes":"10","order":"random"}`, playqueue.Progress{Position: 3, Now: now}, 0, false},
		{"nobody playing, first in line", `{"gameMinutes":"10"}`, playqueue.Progress{Position: 1, Now: now}, 0, true},
		{"one game each", `{"gameMinutes":"10"}`, playqueue.Progress{Position: 3, Now: now}, 20 * time.Minute, true},
		{"squads share a game", `{"gameMinutes":"10","partySize":"4"}`, playqueue.Progress{Position: 5, Now: now}, 10 * time.Minute, true},
		{"the running game counts", `{"gameMinutes":"10"}`, playqueue.Progress{Position: 2, CalledAt: now.Add(-4 * time.Minute), Now: now}, 16 * time.Minute, true},
		{"an overlong game adds nothing", `{"gameMinutes":"10"}`, playqueue.Progress{Position: 2, CalledAt: now.Add(-time.Hour), Now: now}, 10 * time.Minute, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wait, known := settings(t, tc.config).Wait(tc.progress)
			require.Equal(t, tc.known, known)
			require.Equal(t, tc.want, wait)
		})
	}
}

func TestTypedTextIsClipped(t *testing.T) {
	require.Equal(t, "Diamond 2 EUW", playqueue.CleanNote("  Diamond\t2\n EUW "))
	require.Len(t, []rune(playqueue.CleanNote(strings.Repeat("é", 200))), 80)
	guest := playqueue.GuestEntry(" Sam  From Work ")
	require.Equal(t, playqueue.ViewerID("guest:sam from work"), guest.ID)
	require.Equal(t, "Sam From Work", guest.Handle())
	require.True(t, guest.ID.Guest())
}

func TestHandlePrefersTheReadableName(t *testing.T) {
	require.Equal(t, "SnackPanda", playqueue.Entry{Login: "snackpanda", Name: "SnackPanda"}.Handle())
	require.Equal(t, "panda_jp", playqueue.Entry{Login: "panda_jp", Name: "パンダ"}.Handle())
}
