// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package draw_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/require"
)

type drawStream struct {
	state  atomic.Pointer[draw.LiveState]
	checks atomic.Int64
}

func (s *drawStream) DrawLiveState(context.Context, uint64) (draw.LiveState, error) {
	state := *s.state.Load()
	s.checks.Add(1)
	return state, nil
}

func (s *drawStream) set(live bool, at time.Time) {
	s.state.Store(&draw.LiveState{Live: live, ChangedAt: at})
}

type drawResume func(fixture, draw.Round, *drawStream)

func (f fixture) goLive(r draw.Round, live *drawStream) {
	f.t.Helper()
	live.set(true, f.now())
	require.NoError(f.t, f.Wake(f.t.Context(), r.Channel))
}

func (f fixture) correctLiveState(r draw.Round, live *drawStream) {
	f.t.Helper()
	f.awaitPauseCheck(r)
	live.set(true, f.now())
	index := valkey.DueIndex{Key: drawKeys(r).Due}
	require.NoError(f.t, index.LapseNow(f.t.Context(), f.client, valkey.DueNotice{Member: string(r.ID), Channel: "draw:due:wake"}))
}

func (f fixture) drawByHand(r draw.Round, _ *drawStream) {
	f.t.Helper()
	f.close(r.Channel)
}

func (f fixture) awaitPauseCheck(r draw.Round) {
	f.t.Helper()
	require.Eventually(f.t, func() bool {
		score := f.client.B().Zscore().Key(drawKeys(r).Due).Member(string(r.ID)).Build()
		due, err := f.client.Do(f.t.Context(), score).AsFloat64()
		return err == nil && time.Until(time.UnixMilli(int64(due))).Round(time.Minute) == time.Minute
	}, 4*time.Second, 25*time.Millisecond)
}

func TestDrawOfflineEntryWindow(t *testing.T) {
	for _, tc := range []struct {
		name          string
		terms         draw.Terms
		liveAtOpen    bool
		offlineOffset time.Duration
		resume        drawResume
	}{
		{name: "giveaway never live closes on time", terms: draw.Terms{Kind: draw.KindGiveaway}},
		{name: "giveaway live at open waits for live", terms: draw.Terms{Kind: draw.KindGiveaway}, liveAtOpen: true, resume: fixture.goLive},
		{name: "giveaway going offline during entries waits for live", terms: draw.Terms{Kind: draw.KindGiveaway}, offlineOffset: time.Millisecond, resume: fixture.goLive},
		{name: "giveaway closes once the stored state is live again", terms: draw.Terms{Kind: draw.KindGiveaway}, liveAtOpen: true, resume: fixture.correctLiveState},
		{name: "mod can draw while offline", terms: draw.Terms{Kind: draw.KindGiveaway}, liveAtOpen: true, resume: fixture.drawByHand},
		{name: "raffle closes while offline", terms: draw.Terms{Kind: draw.KindRaffle, Prize: draw.Prize{Points: 100}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			live := &drawStream{}
			beforeOpen := time.Now().Add(-time.Minute)
			live.set(tc.liveAtOpen, beforeOpen)
			f := newFixture(t, draw.Config{Live: live})
			r := f.openFor(429, tc.terms, time.Second)
			if tc.resume != nil {
				live.set(false, r.OpenedAt.Add(tc.offlineOffset))
				require.NoError(t, f.Wake(t.Context(), r.Channel))
			}
			f.start(f.Store)
			if tc.resume != nil {
				f.awaitPausedEntry(r)
				tc.resume(f, r, live)
			}
			waitRemoved(t, f.client, drawKeys(r))
		})
	}
}

func (f fixture) awaitPausedEntry(r draw.Round) {
	f.t.Helper()
	f.awaitPauseCheck(r)
	round, joinable, err := f.Joinable(f.t.Context(), r.Channel)
	require.NoError(f.t, err)
	require.Equal(f.t, []any{draw.PhaseOpen, false}, []any{round.Phase, joinable})
}

func startOfflineGiveaway(t *testing.T, age time.Duration, terms draw.Terms) (fixture, draw.Round, *drawStream) {
	t.Helper()
	live := &drawStream{}
	live.set(true, time.Now().Add(-time.Minute))
	f := newFixture(t, draw.Config{Live: live})
	now := f.now().Truncate(time.Millisecond)
	terms.Kind, terms.ClosesAt = draw.KindGiveaway, now.Add(time.Second)
	r := f.openRequest(draw.OpenRequest{Channel: 434, OpenedAt: now.Add(-age), Terms: terms})
	live.set(false, f.now())
	f.start(f.Store)
	return f, r, live
}

func TestDrawPausedGiveawayEndsTwoDaysAfterOpening(t *testing.T) {
	f, r, _ := startOfflineGiveaway(t, time.Hour, draw.Terms{})
	f.awaitPauseCheck(r)
	left, err := valkey.TTLSeconds(t.Context(), f.client, drawKeys(r).Round)
	require.NoError(t, err)
	require.InDelta(t, (47 * time.Hour).Seconds(), left, 60)
}

func TestDrawOfflineGiveawayClosesAtSnapshotExpiry(t *testing.T) {
	f, r, live := startOfflineGiveaway(t, draw.Pins.GiveawayMaxEntryWindow-3*time.Second,
		draw.Terms{Prize: draw.Prize{Item: "poster"}, SnapshotID: "snapshot"})

	require.Eventually(t, func() bool {
		round, joinable, err := f.Joinable(t.Context(), r.Channel)
		return err == nil && round.Phase == draw.PhaseOpen && !joinable && live.checks.Load() >= 2
	}, 3*time.Second, 25*time.Millisecond)
	waitRemoved(t, f.client, drawKeys(r))
	require.False(t, f.join(r, "11").Open)
}

func TestDrawOfflineClaimClock(t *testing.T) {
	for _, tc := range []struct {
		name   string
		pauses bool
		resume drawResume
	}{
		{"can claim during a pause", true, nil},
		{"live return extends the claim deadline", true, fixture.goLive},
		{"claim clock runs once the stored state is live again", true, fixture.correctLiveState},
		{"giveaway never live runs the claim clock", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ann := make(notices, 5)
			live := &drawStream{}
			live.set(tc.pauses, time.Now().Add(-time.Minute))
			f := newFixture(t, draw.Config{Live: live, Announcer: ann})
			r := f.open(430, draw.Terms{Kind: draw.KindGiveaway, ClaimWindow: 30 * time.Second})
			f.join(r, "11")
			f.close(r.Channel)
			f.start(f.Store)
			slot := ann.next(t, draw.NoticeWinners).Slots[0]
			if tc.pauses {
				f.pauseClaim(r, slot, live, tc.resume)
				return
			}
			now := f.now()
			slot.Deadline = now.Add(100 * time.Millisecond)
			f.rewriteSlots(r, []draw.Slot{slot}, now)
			require.Equal(t, slot.Viewer, ann.next(t, draw.NoticeNoShow).Slots[0].Viewer)
		})
	}
}

func (f fixture) pauseClaim(r draw.Round, slot draw.Slot, live *drawStream, resume drawResume) {
	t := f.t
	t.Helper()
	offlineAt := f.now().Truncate(time.Millisecond)
	live.set(false, offlineAt)
	slot.Deadline = offlineAt.Add(500 * time.Millisecond)
	f.rewriteSlots(r, []draw.Slot{slot}, offlineAt)
	require.NoError(t, f.Wake(t.Context(), r.Channel))
	f.waitClaimClock(r.Channel, false)
	require.Eventually(t, func() bool { return !time.Now().Before(slot.Deadline) }, 2*time.Second, 20*time.Millisecond)
	if resume != nil {
		resume(f, r, live)
		f.waitClaimClock(r.Channel, true)
	}
	result, err := f.Claim(t.Context(), r.Channel, slot.Viewer)
	require.NoError(t, err)
	require.Equal(t, draw.ClaimOutcome{Claimed: 1}, result)
}

func (f fixture) waitClaimClock(ch draw.ChannelID, live bool) {
	f.t.Helper()
	require.Eventually(f.t, func() bool {
		round, _, ok, err := f.Settling(f.t.Context(), ch, draw.KindGiveaway)
		if err != nil || !ok {
			return false
		}
		return round.ClaimPausedAt.IsZero() == live
	}, 4*time.Second, 25*time.Millisecond)
}
