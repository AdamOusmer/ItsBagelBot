// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/idempotency"

	"github.com/google/uuid"

	"go.uber.org/zap"
)

const (
	loyaltyFlushInterval = 500 * time.Millisecond

	loyaltyMaxKeys = 8192

	loyaltyChunk = 1000
)

type publicationOwner struct {
	broadcasterID    uint64
	accountCreatedAt int64
}

type earnKey struct {
	publicationOwner
	viewerID uint64
}

type earnAgg struct {
	points       int64
	watchSeconds uint64
	login        string
	name         string
}

type counterAgg struct {
	broadcasterID uint64
	name          string
	scope         string
	viewerID      uint64
	command       string
}

type bumpAgg struct {
	delta int64
	login string
	name  string
}

type LoyaltyReporter struct {
	backgroundCtx context.Context
	cancel        context.CancelFunc
	pub           bus.Publisher
	log           *zap.Logger
	done          chan struct{}
	finished      chan struct{}
	wake          chan struct{}
	wakeup        counterReporterWake
	earnWake      chan struct{}
	earnWakeup    counterReporterWake

	now     func() time.Time
	flushMu sync.Mutex
	workers sync.WaitGroup
	nextLog time.Time
	earn    counterQueue[earnKey, *earnAgg]
	bumps   counterQueue[counterAgg, *bumpAgg]
}

func NewLoyaltyReporter(pub bus.Publisher, log *zap.Logger) *LoyaltyReporter {
	r := &LoyaltyReporter{
		pub:      pub,
		log:      log,
		now:      time.Now,
		done:     make(chan struct{}),
		finished: make(chan struct{}),
		wake:     make(chan struct{}, 1),
		earnWake: make(chan struct{}, 1),
	}
	r.backgroundCtx, r.cancel = context.WithCancel(context.Background())
	go func() {
		defer close(r.finished)

		ticker := time.NewTicker(loyaltyFlushInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				r.background(context.Background())
			case <-r.wake:
				r.wakeup.flush(r.background)
			case <-r.earnWake:
				r.earnWakeup.flush(r.background)
			case <-r.done:
				return
			}
		}
	}()
	return r
}

func (r *LoyaltyReporter) Earn(e PointEarning) {
	ctx := e.Context
	if ctx == nil {
		ctx = context.Background()
	}
	r.EarnContext(ctx, e)
}

func (r *LoyaltyReporter) EarnContext(ctx context.Context, e PointEarning) {
	if !e.validEarn() {
		return
	}
	key := earnKey{publicationOwner: publicationOwner{e.BroadcasterID, e.AccountCreatedAt}, viewerID: e.ViewerID}

	if !r.earn.begin(ctx) {
		return
	}
	partition := r.earn.partition(data.EarnedSubject(key.broadcasterID))
	partition.join(ctx, key)
	agg := partition.aggregate[key]
	if agg == nil {
		agg = &earnAgg{}
		partition.aggregate[key] = agg
		r.earn.keys++
	}
	agg.add(data.LoyaltyEarnEntry{ViewerLogin: e.Login, ViewerName: e.Name, Points: e.Points, WatchSeconds: e.WatchSeconds})

	overflow := r.earn.keys >= loyaltyMaxKeys
	r.earn.mu.Unlock()

	if overflow {
		r.earnWakeup.nudge(r.earnWake)
	}
}

func (e PointEarning) validEarn() bool {
	return e.BroadcasterID != 0 && e.ViewerID != 0 && (e.Points != 0 || e.WatchSeconds != 0)
}

func earnedTotal(current, delta int64) int64 {
	if delta > 0 && current > math.MaxInt64-delta {
		return math.MaxInt64
	}
	if delta < 0 && current < math.MinInt64-delta {
		return math.MinInt64
	}
	return current + delta
}

func (agg *earnAgg) add(entry data.LoyaltyEarnEntry) {
	agg.points = earnedTotal(agg.points, entry.Points)
	agg.watchSeconds += min(entry.WatchSeconds, math.MaxUint64-agg.watchSeconds)
	if entry.ViewerLogin != "" && agg.login != entry.ViewerLogin {
		agg.login = strings.Clone(entry.ViewerLogin)
	}
	if entry.ViewerName != "" && agg.name != entry.ViewerName {
		agg.name = strings.Clone(entry.ViewerName)
	}
}

type CounterBumpTarget struct {
	BroadcasterID uint64
	Name          string
	Scope         string
	Viewer        Viewer
	Command       string
}

func ChannelBump(broadcasterID uint64, name string) CounterBumpTarget {
	return CounterBumpTarget{BroadcasterID: broadcasterID, Name: name, Scope: data.CounterScopeChannel}
}

func BotBump(name string) CounterBumpTarget {
	return CounterBumpTarget{Name: name, Scope: data.CounterScopeBot}
}

func (r *LoyaltyReporter) BumpBot(name string, delta int64) {
	r.Bump(BotBump(name), delta)
}

func (r *LoyaltyReporter) BumpChannel(broadcasterID uint64, name string, delta int64) {
	r.Bump(ChannelBump(broadcasterID, name), delta)
}

func (r *LoyaltyReporter) Bump(target CounterBumpTarget, delta int64) {
	r.BumpContext(context.Background(), target, delta)
}

func (r *LoyaltyReporter) BumpContext(ctx context.Context, target CounterBumpTarget, delta int64) {
	name, viewer := target.Name, target.Viewer
	if !target.acceptsDelta(counterDelta(delta)) {
		return
	}
	key := counterAgg{
		broadcasterID: target.BroadcasterID,
		name:          strings.Clone(name),
		scope:         strings.Clone(target.Scope),
		viewerID:      viewer.ID,
		command:       strings.Clone(target.Command),
	}

	if !r.bumps.begin(ctx) {
		return
	}
	partition := r.bumps.partition(data.CounterSubject(key.broadcasterID))
	agg := partition.aggregate[key]
	if agg == nil {
		agg = &bumpAgg{}
		partition.aggregate[key] = agg
		r.bumps.keys++
	}
	if !agg.acceptsDelta(counterDelta(delta)) {
		r.bumps.mu.Unlock()
		idempotency.Fail(ctx, errors.New("counter window exceeds signed integer range"))
		r.log.Error("counter window exceeds signed integer range")
		return
	}
	agg.delta += delta
	partition.join(ctx, key)
	if viewer.Login != "" {
		agg.login = strings.Clone(viewer.Login)
	}
	if viewer.Name != "" {
		agg.name = strings.Clone(viewer.Name)
	}
	overflow := r.bumps.keys >= loyaltyMaxKeys
	r.bumps.mu.Unlock()

	if overflow {
		r.nudge()
	}
}

type counterDelta int64

func (target CounterBumpTarget) acceptsDelta(delta counterDelta) bool {
	if target.Name == "" {
		return false
	}
	if delta == 0 || delta < counterDelta(-data.MaxCounter) {
		return false
	}
	if data.SystemCounter(target.Name) && delta < 0 {
		return false
	}
	return (target.BroadcasterID == 0) == (target.Scope == data.CounterScopeBot)
}

func (agg *bumpAgg) acceptsDelta(delta counterDelta) bool {
	if delta > 0 {
		return agg.delta <= data.MaxCounter-int64(delta)
	}
	return agg.delta >= -data.MaxCounter-int64(delta)
}

func (r *LoyaltyReporter) nudge() {
	r.wakeup.nudge(r.wake)
}

func (r *LoyaltyReporter) flush(ctx context.Context) {
	r.flushWith(ctx, counterPublicationAttempt{now: r.clock()})
}

func (r *LoyaltyReporter) background(ctx context.Context) {
	if r.backgroundCtx != nil {
		ctx = r.backgroundCtx
	}
	r.flushWith(ctx, counterPublicationAttempt{now: r.clock(), background: true})
}

func (r *LoyaltyReporter) flushWith(ctx context.Context, attempt counterPublicationAttempt) {
	r.flushMu.Lock()
	defer r.flushMu.Unlock()
	if !attempt.closing {
		select {
		case <-r.done:
			return
		default:
		}
	}
	pass := &counterPass{ctx: ctx, pub: r.pub, log: r.log, attempt: attempt, workers: &r.workers, clock: r.clock}
	r.earn.flush(pass, earnedPublications)
	r.bumps.flush(pass, bumpPublications)
	if !attempt.background {
		pass.workers.Wait()
	}
	backlog := r.backlog()
	backlog.log(r.log, &r.nextLog, r.clock())
}

func joinGeneration(ctx context.Context, generation **idempotency.Handoff) {
	if *generation == nil {
		*generation = &idempotency.Handoff{}
	}
	idempotency.Join(ctx, *generation)
	bus.HoldDelivery(ctx)
}

func (r *LoyaltyReporter) backlog() counterReporterBacklog {
	earn, ep, ed := r.earn.counts()
	bumps, bp, bd := r.bumps.counts()
	r.wakeup.pending.Store(bp > 0)
	r.earnWakeup.pending.Store(ep > 0)
	return counterReporterBacklog{bumps: bumps, earn: earn, pending: ep + bp, dropped: ed + bd}
}

func (r *LoyaltyReporter) clock() time.Time {
	if r.now == nil {
		return time.Now()
	}
	return r.now()
}

func earnedPublications(earn map[earnKey]*earnAgg, joins map[earnKey]*idempotency.Handoff) counterPublications {
	handoffs := map[publicationOwner][]*idempotency.Handoff{}
	perUser := map[publicationOwner][]data.LoyaltyEarnEntry{}
	for key, agg := range earn {
		owner := key.publicationOwner
		if joins != nil {
			handoffs[owner] = append(handoffs[owner], joins[key])
		}
		perUser[owner] = append(perUser[owner], data.LoyaltyEarnEntry{
			ViewerID:     key.viewerID,
			ViewerLogin:  agg.login,
			ViewerName:   agg.name,
			Points:       agg.points,
			WatchSeconds: agg.watchSeconds,
		})
	}
	return publishPerUser(perUser, handoffs, data.EarnedSubject, func(owner publicationOwner, batchID string, chunk []data.LoyaltyEarnEntry) any {
		return data.LoyaltyEarnedDTO{BatchID: batchID, UserID: owner.broadcasterID, AccountCreatedAt: owner.accountCreatedAt, Entries: chunk}
	})
}

func bumpPublications(bumps map[counterAgg]*bumpAgg, joins map[counterAgg]*idempotency.Handoff) counterPublications {
	handoffs := map[publicationOwner][]*idempotency.Handoff{}
	perUser := map[publicationOwner][]data.CounterBumpEntry{}
	for key, agg := range bumps {
		owner := publicationOwner{broadcasterID: key.broadcasterID}
		if joins != nil {
			handoffs[owner] = append(handoffs[owner], joins[key])
		}
		perUser[owner] = append(perUser[owner], data.CounterBumpEntry{
			Name:        key.name,
			Scope:       key.scope,
			ViewerID:    key.viewerID,
			ViewerLogin: agg.login,
			ViewerName:  agg.name,
			Command:     key.command,
			Delta:       agg.delta,
		})
	}
	return publishPerUser(perUser, handoffs, data.CounterSubject, func(owner publicationOwner, batchID string, chunk []data.CounterBumpEntry) any {
		return data.CounterBumpedDTO{BatchID: batchID, UserID: owner.broadcasterID, Bumps: chunk}
	})
}

func publishPerUser[E any](perUser map[publicationOwner][]E, handoffs map[publicationOwner][]*idempotency.Handoff, subject func(uint64) string, wrap func(owner publicationOwner, batchID string, chunk []E) any) counterPublications {
	pending := make(counterPublications, 0, len(perUser))
	for owner, entries := range perUser {
		for start := 0; start < len(entries); start += loyaltyChunk {
			chunk := entries[start:min(start+loyaltyChunk, len(entries))]
			batchID := uuid.NewString()
			var listeners []*idempotency.Handoff
			if hs := handoffs[owner]; hs != nil {
				listeners = hs[start : start+len(chunk)]
			}
			pending = append(pending, counterPublication{
				handoffs: listeners, id: batchID, subject: subject(owner.broadcasterID), payload: wrap(owner, batchID, chunk),
				entries: len(chunk),
			})
		}
	}
	return pending
}

func (r *LoyaltyReporter) Close() {
	close(r.done)
	r.earn.stop()
	r.bumps.stop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if r.cancel != nil {
		defer r.cancel()
		stop := context.AfterFunc(ctx, r.cancel)
		defer stop()
	}
	<-r.finished
	r.flushWith(ctx, counterPublicationAttempt{now: r.clock(), final: true, closing: true})
	r.backlog().shutdown(r.log)
}
