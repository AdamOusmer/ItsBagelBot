// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/idempotency"
)

const (
	botStatsFlushInterval = time.Second

	counterMessagesProcessed = data.CounterMessagesProcessed
	counterEventsProcessed   = data.CounterEventsProcessed

	counterCommandsAnswered = data.CounterCommandsAnswered

	channelStatsFlushKeys = 4096
)

type botStats struct {
	flushMu      sync.Mutex
	completionMu sync.Mutex
	next         *idempotency.Handoff
	flushCtx     context.Context
	events       atomic.Int64
	messages     atomic.Int64

	channels map[uint64]chanTally

	bumper   CounterBumper
	done     chan struct{}
	finished chan struct{}
	wake     chan struct{}
}

type chanTally struct {
	events   int64
	messages int64
	answered int64
	redeemed int64
	points   int64
}

func newBotStats(bumper CounterBumper) *botStats {
	s := &botStats{bumper: bumper, done: make(chan struct{}), finished: make(chan struct{}), wake: make(chan struct{}, 1), channels: map[uint64]chanTally{}}
	go func() {
		defer close(s.finished)
		ticker := time.NewTicker(botStatsFlushInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.flush()
			case <-s.wake:
				s.flush()
			case <-s.done:
				return
			}
		}
	}()
	return s
}

type delta struct{ events, messages int64 }

func chatDelta(n counterDelta) delta  { return delta{events: int64(n), messages: int64(n)} }
func eventDelta(n counterDelta) delta { return delta{events: int64(n)} }

func (s *botStats) count(broadcasterID uint64, d delta) {
	if s == nil {
		return
	}
	addStat(&s.events, d.events)
	addStat(&s.messages, d.messages)
	if broadcasterID != 0 {
		s.countChannel(broadcasterID, d)
	}
}

func (s *botStats) countChannel(broadcasterID uint64, d delta) {
	tally := s.channelTallyLocked(broadcasterID)
	addTally(&tally.events, counterDelta(d.events))
	addTally(&tally.messages, counterDelta(d.messages))
	s.channels[broadcasterID] = tally
}

func (s *botStats) countAnswered(broadcasterID uint64) {
	if s == nil || broadcasterID == 0 {
		return
	}
	tally := s.channelTallyLocked(broadcasterID)
	addTally(&tally.answered, 1)
	s.channels[broadcasterID] = tally
}

func (s *botStats) countRedeemed(broadcasterID uint64, points int64) {
	tally := s.channelTallyLocked(broadcasterID)
	addTally(&tally.redeemed, 1)
	addTally(&tally.points, counterDelta(points))
	s.channels[broadcasterID] = tally
}

func (s *botStats) channelTallyLocked(broadcasterID uint64) chanTally {
	tally, seen := s.channels[broadcasterID]
	if !seen && len(s.channels)+1 == channelStatsFlushKeys {
		s.nudge()
	}
	return tally
}

func (s *botStats) nudge() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *botStats) flush() {
	s.flushMu.Lock()
	defer s.flushMu.Unlock()
	s.completionMu.Lock()
	ctx, work := idempotency.NewWork(context.Background())
	generation := s.next
	s.next = nil
	batch := s.drainStats(ctx)
	s.completionMu.Unlock()
	batch.flushTotals()
	batch.flushChannels()
	if generation != nil {
		work.Watch(func(r idempotency.Result) {
			if r.Final {
				generation.Resolve(r.Err)
			} else {
				generation.Notify(r.Err)
			}
		})
	}
	work.Seal(nil)
}

func (s *botStats) drainStats(ctx context.Context) *botStats {
	batch := &botStats{bumper: s.bumper, flushCtx: ctx}
	batch.events.Store(s.events.Swap(0))
	batch.messages.Store(s.messages.Swap(0))
	batch.channels, s.channels = s.channels, map[uint64]chanTally{}
	return batch
}

func (s *botStats) record(ctx context.Context, update func()) {
	if s == nil {
		return
	}
	s.completionMu.Lock()
	update()
	joinGeneration(ctx, &s.next)
	s.completionMu.Unlock()
}

func (s *botStats) flushTotals() {
	s.bump(BotBump(counterEventsProcessed), counterDelta(s.events.Swap(0)))
	s.bump(BotBump(counterMessagesProcessed), counterDelta(s.messages.Swap(0)))
}

func (s *botStats) flushChannels() {
	for id, tally := range s.channels {
		s.bump(ChannelBump(id, counterEventsProcessed), counterDelta(tally.events))
		s.bump(ChannelBump(id, counterMessagesProcessed), counterDelta(tally.messages))
		s.bump(ChannelBump(id, counterCommandsAnswered), counterDelta(tally.answered))
		s.bump(ChannelBump(id, data.CounterRewardsRedeemed), counterDelta(tally.redeemed))
		s.bump(ChannelBump(id, data.CounterPointsRedeemed), counterDelta(tally.points))
	}
}

func (s *botStats) bump(target CounterBumpTarget, change counterDelta) {
	if change == 0 {
		return
	}
	if reporter, ok := s.bumper.(*LoyaltyReporter); ok {
		ctx := s.flushCtx
		if ctx == nil {
			ctx = context.Background()
		}
		reporter.BumpContext(ctx, target, int64(change))
		return
	}
	if target.Scope == data.CounterScopeBot {
		s.bumper.BumpBot(target.Name, int64(change))
		return
	}
	s.bumper.BumpChannel(target.BroadcasterID, target.Name, int64(change))
}

func (s *botStats) Close() {
	close(s.done)
	<-s.finished
	s.flush()
}

// Counter windows must remain nonnegative and within the signed integer range.
func addStat(counter *atomic.Int64, delta int64) {
	if delta <= 0 {
		return
	}
	for {
		old := counter.Load()
		if old < 0 || old > data.MaxCounter-delta {
			return
		}
		if counter.CompareAndSwap(old, old+delta) {
			return
		}
	}
}

func addTally(value *int64, change counterDelta) {
	delta := int64(change)
	if delta <= 0 {
		return
	}
	if *value >= 0 && *value <= data.MaxCounter-delta {
		*value += delta
	}
}
