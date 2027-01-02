// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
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
	useFlushInterval = 500 * time.Millisecond

	useMaxKeys = 1024
)

type useKey struct {
	commandID int
	userID    uint64
	name      string
}

func (key useKey) subject() string {
	if key.commandID > 0 {
		return data.CommandUseSubject(key.userID)
	}
	return data.SubjectCommandUsed
}

type useReporter struct {
	backgroundCtx context.Context
	cancel        context.CancelFunc
	pub           bus.Publisher
	log           *zap.Logger
	done          chan struct{}
	finished      chan struct{}
	wake          chan struct{}
	wakeup        counterReporterWake
	flushMu       sync.Mutex
	workers       sync.WaitGroup
	now           func() time.Time
	nextLog       time.Time

	uses counterQueue[useKey, int64]
}

func newUseReporter(pub bus.Publisher, log *zap.Logger) *useReporter {
	r := &useReporter{
		pub:      pub,
		now:      time.Now,
		log:      log,
		done:     make(chan struct{}),
		finished: make(chan struct{}),
		wake:     make(chan struct{}, 1),
	}
	r.backgroundCtx, r.cancel = context.WithCancel(context.Background())
	go func() {
		defer close(r.finished)

		ticker := time.NewTicker(useFlushInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				r.background(context.Background())
			case <-r.wake:
				r.wakeup.flush(r.background)
			case <-r.done:
				return
			}
		}
	}()
	return r
}

func (r *useReporter) Record(userID uint64, name string) {
	r.RecordContext(context.Background(), useKey{userID: userID, name: name})
}

func (r *useReporter) RecordContext(ctx context.Context, key useKey) {
	key.name = strings.Clone(key.name)
	userID, name := key.userID, key.name
	if userID == 0 || name == "" {
		return
	}

	if !r.uses.begin(ctx) {
		return
	}
	partition := r.uses.partition(key.subject())
	if partition.aggregate[key] >= data.MaxCounter {
		r.uses.mu.Unlock()
		idempotency.Fail(ctx, errors.New("command use window exceeds exact integer range"))
		r.log.Error("command use window exceeds exact integer range")
		return
	}
	if partition.aggregate[key] == 0 {
		r.uses.keys++
	}
	partition.aggregate[key]++
	partition.join(ctx, key)
	full := r.uses.keys >= useMaxKeys
	r.uses.mu.Unlock()
	if full {
		r.wakeup.nudge(r.wake)
	}
}

func (r *useReporter) flush(ctx context.Context) {
	r.flushWith(ctx, counterPublicationAttempt{now: r.clock()})
}

func (r *useReporter) background(ctx context.Context) {
	if r.backgroundCtx != nil {
		ctx = r.backgroundCtx
	}
	r.flushWith(ctx, counterPublicationAttempt{now: r.clock(), background: true})
}

func (r *useReporter) flushWith(ctx context.Context, attempt counterPublicationAttempt) {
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
	r.uses.flush(pass, usePublications)
	if !attempt.background {
		pass.workers.Wait()
	}
	backlog := r.backlog()
	backlog.log(r.log, &r.nextLog, r.clock())
}

func usePublications(pend map[useKey]int64, joins map[useKey]*idempotency.Handoff) counterPublications {
	pending := make(counterPublications, 0, len(pend))
	for key, n := range pend {
		batchID := uuid.NewString()
		pending = append(pending, counterPublication{handoffs: []*idempotency.Handoff{joins[key]}, id: batchID, subject: key.subject(), entries: 1, payload: data.CommandUsedDTO{
			BatchID: batchID, CommandID: key.commandID, UserID: key.userID, Name: key.name, Count: n,
		}})
	}
	return pending
}

func (r *useReporter) clock() time.Time {
	if r.now == nil {
		return time.Now()
	}
	return r.now()
}

func (r *useReporter) backlog() counterReporterBacklog {
	uses, pending, dropped := r.uses.counts()
	r.wakeup.pending.Store(pending > 0)
	return counterReporterBacklog{uses: uses, pending: pending, dropped: dropped}
}

func (r *useReporter) Close() {
	close(r.done)
	r.uses.stop()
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
