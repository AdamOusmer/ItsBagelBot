// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
)

const (
	boardSeedLimit = 100
	boardSeedRetry = time.Minute
)

var (
	boardCounters   = []projection.CounterName{data.CounterMessagesProcessed, data.CounterEventsProcessed}
	channelCounters = []projection.CounterName{
		data.CounterMessagesProcessed, data.CounterEventsProcessed,
		data.CounterCommandsAnswered, data.CounterModActionsTaken,
	}
)

var errLiveSeedRead = errors.New("live counter seed: loyalty read failed")

type liveCounterStore interface {
	ApplyLiveCounters(ctx context.Context, batches []projection.LiveBatch) ([]projection.LiveOutcome, error)
	SeedLiveCounterBatch(ctx context.Context, seeds map[uint64][]projection.CounterValue, seededAt time.Time) error
	GetLiveCounters(ctx context.Context, userID uint64, names []projection.CounterName) (map[projection.CounterName]int64, bool, error)
	BoardSeeded(ctx context.Context, name projection.CounterName) (bool, error)
	SeedBoard(ctx context.Context, name projection.CounterName, entries []projection.BoardEntry) error
	DeleteLiveCounters(ctx context.Context, userID uint64, boards []projection.CounterName) error
}

type liveScope struct {
	scope  string
	names  []projection.CounterName
	boards bool
}

func liveScopeFor(userID uint64) liveScope {
	if userID == 0 {
		return liveScope{scope: data.CounterScopeBot, names: boardCounters}
	}
	return liveScope{scope: data.CounterScopeChannel, names: channelCounters, boards: true}
}

func (s liveScope) tracks(b data.CounterBumpEntry) bool {
	return b.Scope == s.scope && b.ViewerID == 0 && b.Command == ""
}

func (s liveScope) values(totals map[projection.CounterName]int64) []projection.CounterValue {
	out := make([]projection.CounterValue, 0, len(s.names))
	for _, name := range s.names {
		out = append(out, projection.CounterValue{
			Name: name, Value: totals[name], Board: s.boards && slices.Contains(boardCounters, name),
		})
	}
	return out
}

func (s liveScope) deltas(bumps []data.CounterBumpEntry) []projection.CounterValue {
	sums := map[projection.CounterName]int64{}
	for _, b := range bumps {
		if s.tracks(b) {
			sums[projection.CounterName(b.Name)] += b.Delta
		}
	}
	return slices.DeleteFunc(s.values(sums),
		func(v projection.CounterValue) bool { return v.Value == 0 })
}

func (p *Projector) HandleCounterBumps(msg *bus.Message) error {
	var dto data.CounterBumpedDTO
	if err := codec.Unmarshal(msg.Payload, &dto); err != nil {
		p.drop(msg, data.SubjectLoyaltyCounters, err)
		return nil
	}
	if err := dto.ValidatePartition(msg.Subject()); err != nil {
		p.drop(msg, data.SubjectLoyaltyCounters, err)
		return nil
	}
	storedAt := msg.StoredAt()
	if storedAt.IsZero() {
		storedAt = time.Now()
	}
	return p.applyCounterBumps(msg.Context(), msg.UUID, storedAt, dto)
}

func liveCounterBatches(msgID string, storedAt time.Time, dto data.CounterBumpedDTO) []projection.LiveBatch {
	owners := dto.Owners()
	batches := make([]projection.LiveBatch, 0, len(owners))
	for _, owner := range owners {
		deltas := liveScopeFor(owner.UserID).deltas(owner.Bumps)
		if len(deltas) == 0 {
			continue
		}
		id := msgID
		if dto.Channels != nil {
			id += ":" + strconv.FormatUint(owner.UserID, 10)
		}
		batches = append(batches, projection.LiveBatch{UserID: owner.UserID, MsgID: id, StoredAt: storedAt, Deltas: deltas})
	}
	return batches
}

func (p *Projector) applyCounterBumps(ctx context.Context, msgID string, storedAt time.Time, dto data.CounterBumpedDTO) error {
	if p.live == nil {
		return nil
	}
	batches := liveCounterBatches(msgID, storedAt, dto)
	if len(batches) == 0 {
		return nil
	}
	outcomes, err := p.live.ApplyLiveCounters(ctx, batches)
	var cold []uint64
	for i, out := range outcomes {
		if out == projection.LiveNeedsSeed {
			cold = append(cold, batches[i].UserID)
		}
	}
	if len(cold) == 0 {
		return err
	}
	return errors.Join(err, p.seedLiveCounters(ctx, cold...))
}

func (p *Projector) seedLiveCounters(ctx context.Context, ids ...uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.loyalty == nil {
		return errLiveSeedRead
	}
	seeds, err := p.loyalty.snapshot(ctx, ids)
	if err != nil {
		return err
	}
	// Stamped after the reads: a batch the reads may already include is skipped, never counted twice.
	return p.live.SeedLiveCounterBatch(ctx, seeds, time.Now())
}

func (p *Projector) liveTotals(ctx context.Context, userID uint64, names []projection.CounterName) (map[projection.CounterName]int64, bool) {
	if p.live == nil {
		return nil, false
	}
	values, seeded, err := p.live.GetLiveCounters(ctx, userID, names)
	if err != nil {
		return nil, false
	}
	if seeded {
		return values, true
	}
	if p.seedLiveCounters(ctx, userID) != nil {
		return nil, false
	}
	values, seeded, err = p.live.GetLiveCounters(ctx, userID, names)
	return values, seeded && err == nil
}

func (p *Projector) SeedBoards(ctx context.Context) {
	if p.live == nil || p.loyalty == nil {
		return
	}
	for _, name := range boardCounters {
		for !p.seedBoard(ctx, name) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(boardSeedRetry):
			}
		}
	}
}

func (p *Projector) seedBoard(ctx context.Context, name projection.CounterName) bool {
	done, err := p.live.BoardSeeded(ctx, name)
	if err != nil {
		return false
	}
	if done {
		return true
	}
	rows, ok := p.loyalty.board(ctx, string(name), boardSeedLimit)
	if !ok {
		return false
	}
	entries := make([]projection.BoardEntry, 0, len(rows))
	for _, row := range rows {
		if id, err := strconv.ParseUint(row.UserID, 10, 64); err == nil {
			entries = append(entries, projection.BoardEntry{UserID: id, Value: row.Value})
		}
	}
	return p.live.SeedBoard(ctx, name, entries) == nil
}
