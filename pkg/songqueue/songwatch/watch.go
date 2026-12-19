// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songwatch

import (
	"context"
	"errors"
	"math/rand/v2"
	"strconv"
	"sync"
	"time"

	"ItsBagelBot/pkg/valkey"

	"github.com/google/uuid"
	valkey_go "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

const (
	dueKey      = valkey.SongWatchDue
	wakeChannel = valkey.SongWatchWake
	leasePrefix = "songwatch:lease:"
	pagesPrefix = "songwatch:pages:"

	pageTTL    = 90 * time.Second
	idleDelay  = time.Minute
	pollEvery  = 10 * time.Second
	endSlack   = time.Second
	errorDelay = 30 * time.Second
	maxJitter  = time.Second

	sweepPoll = 5 * time.Second
	leaseTTL  = 30 * time.Second
	dueBatch  = 100
)

type Observation struct {
	Hold      time.Duration
	Remaining time.Duration
	Drained   bool
	HandoffIn time.Duration
}

type Observer func(ctx context.Context, channel uint64, overlay bool) (Observation, error)

type Watch struct {
	MigrateLegacy bool
	jobs          sync.WaitGroup
	running       sync.Map
	wake          chan struct{}
	client        valkey_go.Client
	due           valkey.DueIndex
	observe       Observer
	jitter        func() time.Duration
	log           *zap.Logger
}

func New(client valkey_go.Client, observe Observer, log *zap.Logger) *Watch {
	if log == nil {
		log = zap.NewNop()
	}
	return &Watch{
		wake:    make(chan struct{}, 1),
		client:  valkey.Primary(client),
		due:     valkey.DueIndex{Key: dueKey},
		observe: observe,
		jitter:  func() time.Duration { return rand.N(maxJitter) },
		log:     log,
	}
}

func (w *Watch) Wake(ctx context.Context, channel uint64) error {
	return w.due.LapseNow(ctx, w.client, valkey.DueNotice{Member: strconv.FormatUint(channel, 10), Channel: wakeChannel})
}

func pagesOf(channel uint64) valkey.DueIndex {
	return valkey.DueIndex{Key: pagesPrefix + strconv.FormatUint(channel, 10)}
}

// Open keeps an overlay page counted for pageTTL; a page not yet counted wakes the watch so it gets a frame now.
func (w *Watch) Open(ctx context.Context, channel uint64, page string) error {
	first, err := pagesOf(channel).Renew(ctx, w.client, valkey.DueEntry{Member: page, After: pageTTL})
	if err != nil || !first {
		return err
	}
	return w.Wake(ctx, channel)
}

func (w *Watch) Close(ctx context.Context, channel uint64, page string) error {
	return pagesOf(channel).Remove(ctx, w.client, page)
}

func (w *Watch) watched(ctx context.Context, channel uint64) (bool, error) {
	pages := pagesOf(channel)
	gone, next, err := pages.Lapsed(ctx, w.client, dueBatch)
	for _, page := range gone {
		err = errors.Join(err, pages.Remove(ctx, w.client, page))
	}
	return next >= 0, err
}

func nextLook(obs Observation, err error, overlay bool) time.Duration {
	switch {
	case obs.Hold > 0:
		return obs.Hold
	case err != nil && obs.HandoffIn <= 0:
		return errorDelay
	case obs.Drained:
		return 0
	case obs.HandoffIn > 0:
		return handoffDelay(obs.HandoffIn, overlay)
	}
	return playbackDelay(obs.Remaining, overlay)
}

func playbackDelay(remaining time.Duration, overlay bool) time.Duration {
	switch {
	case !overlay && remaining <= 0:
		return idleDelay
	case !overlay, remaining > 0 && remaining < pollEvery:
		return remaining + endSlack
	}
	return pollEvery
}

func handoffDelay(delay time.Duration, overlay bool) time.Duration {
	if overlay {
		return min(delay, pollEvery)
	}
	return delay
}

func (w *Watch) Run(ctx context.Context) {
	defer w.jobs.Wait()
	go w.listen(ctx, wakeChannel, w.notify)
	pending := w.MigrateLegacy
	for ctx.Err() == nil {
		if pending {
			pending = w.migrate(ctx)
		}
		pause(ctx, w.wake, w.sweep(ctx))
	}
}

func (w *Watch) migrate(ctx context.Context) bool {
	if err := valkey.MigrateSongWatches(ctx, w.client, dueBatch); err != nil {
		w.log.Warn("songwatch migration failed", zap.Error(err))
		return true
	}
	return false
}

func (w *Watch) notify() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Watch) listen(ctx context.Context, subject string, notify func()) {
	for ctx.Err() == nil {
		sub := valkey_go.WithOnSubscriptionHook(ctx, func(event valkey_go.PubSubSubscription) {
			if event.Kind == "subscribe" {
				notify()
			}
		})
		err := valkey.OnPublish(sub, w.client, subject, notify)
		if ctx.Err() != nil {
			return
		}
		w.log.Warn("songwatch wake subscription stopped", zap.Error(err))
		pause(ctx, nil, sweepPoll)
	}
}

func pause(ctx context.Context, wake <-chan struct{}, delay time.Duration) {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-wake:
	case <-timer.C:
	}
}

func (w *Watch) sweep(ctx context.Context) time.Duration {
	members, next, err := w.due.Lapsed(ctx, w.client, dueBatch)
	if err != nil {
		w.log.Warn("songwatch sweep failed", zap.Error(err))
		return sweepPoll
	}
	var drain func()
	if len(members) == dueBatch {
		drain = sync.OnceFunc(w.notify)
	}
	for _, member := range members {
		w.start(ctx, member, drain)
	}
	if next >= 0 {
		return min(next+time.Millisecond, sweepPoll)
	}
	return sweepPoll
}

func (w *Watch) start(ctx context.Context, member string, drain func()) {
	if w.running.CompareAndSwap(member, false, true) {
		return
	}
	if _, busy := w.running.LoadOrStore(member, false); busy {
		return
	}
	w.jobs.Go(func() {
		err := w.look(ctx, member, drain)
		again, _ := w.running.LoadAndDelete(member)
		if again == true {
			w.notify()
		}
		w.logFailure(ctx, member, err)
	})
}

func (w *Watch) look(ctx context.Context, member string, drain func()) error {
	work, cancel := context.WithTimeout(ctx, leaseTTL-time.Second)
	defer cancel()
	lock := valkey.NewOwnerLock(w.client, leasePrefix+member, uuid.NewString())
	owned, err := lock.Acquire(work, leaseTTL)
	if err != nil || !owned {
		return err
	}
	err = w.step(work, member, drain)
	release, stop := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer stop()
	return errors.Join(err, lock.Release(release))
}

func (w *Watch) step(ctx context.Context, member string, drain func()) error {
	channel, err := strconv.ParseUint(member, 10, 64)
	if err != nil {
		return errors.Join(err, w.due.Remove(ctx, w.client, member))
	}
	job, due, err := w.due.Reserve(ctx, w.client, valkey.DueEntry{Member: member, After: leaseTTL})
	if err != nil || !due {
		return err
	}
	if drain != nil {
		drain()
	}
	after, err := w.runJob(ctx, channel)
	if after > 0 {
		after += w.jitter()
	}
	finishErr := job.Finish(ctx, w.client, after)
	if after > 0 && after < sweepPoll {
		w.notify()
	}
	return errors.Join(err, finishErr)
}

func (w *Watch) runJob(ctx context.Context, channel uint64) (time.Duration, error) {
	overlay, err := w.watched(ctx, channel)
	if err != nil {
		return errorDelay, err
	}
	obs, err := w.observe(ctx, channel, overlay)
	return nextLook(obs, err, overlay), err
}

func (w *Watch) logFailure(ctx context.Context, member string, err error) {
	if err != nil && ctx.Err() == nil {
		w.log.Warn("songwatch look failed", zap.String("channel", member), zap.Error(err))
	}
}
