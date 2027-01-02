// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package draw

import (
	"context"

	"ItsBagelBot/pkg/valkey"

	valkey_go "github.com/valkey-io/valkey-go"
)

type RoundView struct {
	Round
	Slots   []Slot
	Entries int
	Refused int64
}

type LiveReader struct{ client valkey_go.Client }

func NewLiveReader(client valkey_go.Client) LiveReader {
	return LiveReader{client: valkey.Primary(client)}
}

func (r LiveReader) Live(ctx context.Context, ch ChannelID) ([]RoundView, error) {
	ids, err := valkey.ActiveRounds(ctx, r.client, activeKey(ch))
	if err != nil {
		return nil, err
	}
	var rounds []RoundView
	for _, id := range ids {
		raw, err := keysFor(ch, RoundID(id)).View(ctx, r.client)
		data, err := decodeSnapshot(RoundID(id), raw, err)
		if err != nil {
			return nil, err
		}
		if livePhase(data.round.Phase) {
			rounds = append(rounds, RoundView{Round: data.round, Slots: data.slots,
				Entries: int(data.stored.EntryCount), Refused: data.stored.Refused})
		}
	}
	return rounds, nil
}

func livePhase(phase Phase) bool {
	switch phase {
	case PhaseOpen, PhaseClosing, PhaseSettling:
		return true
	default:
		return false
	}
}
