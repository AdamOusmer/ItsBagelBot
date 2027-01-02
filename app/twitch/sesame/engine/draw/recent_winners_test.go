// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package draw_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
)

type noStoredWinners struct{ engine.GiveawayWinnersStore }

func (noStoredWinners) WonWithin(context.Context, uint64, []uint64, time.Time) ([]uint64, error) {
	return nil, nil
}

type overlappingGiveaways struct {
	name             string
	claimed, expired bool
	want             draw.SlotState
}

func TestGiveawaySkipsWinnersOfAnotherLiveGiveaway(t *testing.T) {
	for _, tc := range []overlappingGiveaways{
		{name: "won, waiting for the claim", want: draw.SlotUnfilled},
		{name: "claimed", claimed: true, want: draw.SlotUnfilled},
		{name: "timed out", expired: true, want: draw.SlotWon},
	} {
		t.Run(tc.name, tc.run)
	}
}

func (tc overlappingGiveaways) run(t *testing.T) {
	ann, records := make(notices, 10), make(chan []draw.Slot, 1)
	f := newFixture(t, draw.Config{})
	checker := engine.NewEligibility(nil, nil, nil, engine.RecentWinners{Live: draw.NewLiveReader(f.client), Stored: noStoredWinners{}})
	t.Cleanup(checker.Close)
	first := f.open(435, draw.Terms{Kind: draw.KindGiveaway, ClaimWindow: draw.Pins.ClaimWindowMin, Winners: draw.WinnerPolicy{Count: 2}})
	f.join(first, "11")
	f.join(first, "12")
	f.close(first.Channel)
	f.start(draw.NewStore(f.client, testConfig(draw.Config{Verifier: checker, Announcer: ann, Winners: captureSlots(records)})))
	tc.settleFirst(f, first, ann)

	second := f.open(first.Channel, draw.Terms{Kind: draw.KindGiveaway, Rules: codec.RawMessage(`{"skip_winners_days":7}`)})
	f.join(second, "11")
	checked, err := checker.Verify(t.Context(), draw.Check{Round: second, Viewer: "11"})
	require.NoError(t, err)
	require.Equal(t, tc.want == draw.SlotWon, checked.Pass)
	f.close(second.Channel)
	require.Equal(t, tc.want, take(t, records)[0].State)
}

func (tc overlappingGiveaways) settleFirst(f fixture, round draw.Round, ann notices) {
	f.t.Helper()
	winners := ann.next(f.t, draw.NoticeWinners).Slots
	require.Len(f.t, winners, 2)
	if tc.claimed {
		claim, err := f.Claim(f.t.Context(), round.Channel, "11")
		require.NoError(f.t, err)
		require.Equal(f.t, draw.ClaimOutcome{Claimed: 1}, claim)
	}
	if tc.expired {
		f.expireLine(round, winners)
		ann.next(f.t, draw.NoticeNoShow)
	}
}
