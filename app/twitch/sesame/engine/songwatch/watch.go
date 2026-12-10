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
	dueKey      = "songwatch:due"
	wakeChannel = "songwatch:wake"
	leasePrefix = "songwatch:lease:"
	pagesPrefix = "songwatch:pages:"

	pageTTL    = 90 * time.Second
	pollEvery  = 10 * time.Second
	endSlack   = time.Second
	errorDelay = 30 * time.Second
	maxJitter  = time.Second

	sweepPoll = 5 * time.Second
	leaseTTL  = 15 * time.Second
	dueBatch  = 100
)

type Observation struct {
	Hold      time.Duration
	Remaining time.Duration
}

type Observer func(ctx context.Context, channel uint64) (Observation, error)

type Watch struct {
	client  valkey_go.Client
	due     valkey.DueIndex
	observe Observer
	jitter  func() time.Duration
	log     *zap.Logger
}

func New(client valkey_go.Client, observe Observer, log *zap.Logger) *Watch {
	if log == nil {
		log = zap.NewNop()
	}
	return &Watch{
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

func nextLook(obs Observation, err error) time.Duration {
	switch {
	case err != nil:
		return errorDelay
	case obs.Hold > 0:
		return obs.Hold
	case endsBeforeNextPoll(obs.Remaining):
		return obs.Remaining + endSlack
	}
	return pollEvery
}

func endsBeforeNextPoll(remaining time.Duration) bool {
	return remaining > 0 && remaining < pollEvery
}

func (w *Watch) Run(ctx context.Context) {
	wake := make(chan struct{}, 1)
	go w.listen(ctx, wake)
	for ctx.Err() == nil {
		pause(ctx, wake, w.sweep(ctx))
	}
}

func (w *Watch) listen(ctx context.Context, wake chan<- struct{}) {
	for ctx.Err() == nil {
		err := valkey.OnPublish(ctx, w.client, wakeChannel, func() {
			select {
			case wake <- struct{}{}:
			default:
			}
		})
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
	var looks sync.WaitGroup
	for _, member := range members {
		looks.Go(func() { w.logFailure(ctx, member, w.look(ctx, member)) })
	}
	looks.Wait()
	if next >= 0 {
		return min(next+time.Millisecond, sweepPoll)
	}
	return sweepPoll
}

func (w *Watch) look(ctx context.Context, member string) error {
	work, cancel := context.WithTimeout(ctx, leaseTTL-time.Second)
	defer cancel()
	lock := valkey.NewOwnerLock(w.client, leasePrefix+member, uuid.NewString())
	owned, err := lock.Acquire(work, leaseTTL)
	if err != nil || !owned {
		return err
	}
	err = w.step(work, member)
	release, stop := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer stop()
	return errors.Join(err, lock.Release(release))
}

func (w *Watch) step(ctx context.Context, member string) error {
	channel, err := strconv.ParseUint(member, 10, 64)
	if err != nil {
		return errors.Join(err, w.due.Remove(ctx, w.client, member))
	}
	watched, err := w.watched(ctx, channel)
	if err != nil {
		return errors.Join(err, w.lookAgain(ctx, member, errorDelay))
	}
	if !watched {
		return w.due.Remove(ctx, w.client, member)
	}
	obs, lookErr := w.observe(ctx, channel)
	return errors.Join(lookErr, w.lookAgain(ctx, member, nextLook(obs, lookErr)))
}

func (w *Watch) lookAgain(ctx context.Context, member string, after time.Duration) error {
	_, err := w.due.Renew(ctx, w.client, valkey.DueEntry{Member: member, After: after + w.jitter()})
	return err
}

func (w *Watch) logFailure(ctx context.Context, member string, err error) {
	if err != nil && ctx.Err() == nil {
		w.log.Warn("songwatch look failed", zap.String("channel", member), zap.Error(err))
	}
}
