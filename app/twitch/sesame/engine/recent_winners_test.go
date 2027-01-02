// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/engine/draw"
	"ItsBagelBot/app/twitch/sesame/engine/eligibility"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
)

type recentWinnerReads struct {
	engine.GiveawayWinnersStore
	live    draw.RoundView
	stored  []uint64
	liveErr error
	order   []string
}

func (r *recentWinnerReads) Live(context.Context, draw.ChannelID) ([]draw.RoundView, error) {
	r.order = append(r.order, "live")
	return []draw.RoundView{r.live}, r.liveErr
}

func (r *recentWinnerReads) WonWithin(context.Context, uint64, []uint64, time.Time) ([]uint64, error) {
	r.order = append(r.order, "stored")
	return r.stored, nil
}

func roundWithSlot(round draw.Round, slot draw.Slot) draw.RoundView {
	return draw.RoundView{Round: round, Slots: []draw.Slot{{Viewer: "8", State: draw.SlotWon}, slot}}
}

func TestSkipRecentWinnersReadsLiveGiveaways(t *testing.T) {
	giveaway := draw.Terms{Kind: draw.KindGiveaway, ClaimWindow: time.Minute}
	other := draw.Round{ID: "other", Terms: giveaway}
	drawn := draw.Round{ID: "drawn", Terms: giveaway}
	raffle := draw.Round{ID: "other", Terms: draw.Terms{Kind: draw.KindRaffle}}
	eligible := draw.Verdict{Pass: true}
	skipped := draw.Verdict{Reason: string(eligibility.ReasonRecentWinner), Detail: map[string]string{"need": "7"}}
	liveOnly, both := []string{"live"}, []string{"live", "stored"}
	unavailable := errors.New("live rounds unavailable")
	for _, tc := range []struct {
		name  string
		reads recentWinnerReads
		want  draw.Verdict
		order []string
	}{
		{"won, waiting for the claim", recentWinnerReads{live: roundWithSlot(other, draw.Slot{Viewer: "7", State: draw.SlotWon})}, skipped, liveOnly},
		{"claimed", recentWinnerReads{live: roundWithSlot(other, draw.Slot{Viewer: "7", State: draw.SlotClaimed})}, skipped, liveOnly},
		{"still being checked", recentWinnerReads{live: roundWithSlot(other, draw.Slot{Viewer: "7", State: draw.SlotVerifying})}, eligible, both},
		{"timed out", recentWinnerReads{live: roundWithSlot(other, draw.Slot{Viewer: "7", State: draw.SlotNoShow})}, eligible, both},
		{"ended by a moderator", recentWinnerReads{live: roundWithSlot(other, draw.Slot{Viewer: "7", State: draw.SlotEnded})}, eligible, both},
		{"refused or rerolled", recentWinnerReads{live: roundWithSlot(other, draw.Slot{State: draw.SlotPending, History: []draw.Candidate{{Viewer: "7", Reason: "follow"}}})}, eligible, both},
		{"raffle win", recentWinnerReads{live: roundWithSlot(raffle, draw.Slot{Viewer: "7", State: draw.SlotWon})}, eligible, both},
		{"slot of the giveaway being drawn", recentWinnerReads{live: roundWithSlot(drawn, draw.Slot{Viewer: "7", State: draw.SlotWon})}, eligible, both},
		{"win of a finished giveaway", recentWinnerReads{stored: []uint64{7}}, skipped, both},
		{"live rounds unavailable", recentWinnerReads{liveErr: unavailable}, draw.Verdict{}, liveOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checker := engine.NewEligibility(nil, nil, nil, engine.RecentWinners{Live: &tc.reads, Stored: &tc.reads})
			t.Cleanup(checker.Close)
			round := drawn
			round.Channel, round.Terms.Rules = 2, codec.RawMessage(`{"skip_winners_days":7}`)
			got, err := checker.Verify(t.Context(), draw.Check{Round: round, Viewer: "7"})
			require.ErrorIs(t, err, tc.reads.liveErr)
			require.Equal(t, tc.want, got)
			require.Equal(t, tc.order, tc.reads.order)
		})
	}
}
