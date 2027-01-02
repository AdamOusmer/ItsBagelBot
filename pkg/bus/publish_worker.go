// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"sync"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/monitor"

	"github.com/nats-io/nats.go"
)

type publishBatchWorker struct {
	wire     wireMode
	js       nats.JetStreamContext
	requests chan publishRequest
	spare    chan []publishRequest
	futures  chan []nats.PubAckFuture
	stop     chan struct{}
	done     chan struct{}
	owner    *batchPublisher
	slots    chan struct{}
	acks     sync.WaitGroup

	timer        *time.Timer
	lastDispatch time.Time

	ackTimers sync.Pool

	batchSize int
	batchWait time.Duration

	overlapCommit bool
	ackFirst      bool
	slotHeld      bool
	newAtomic     func() (atomicCohortPublisher, error)
}

func (w *publishBatchWorker) rejectQueued() {
	for len(w.requests) > 0 {
		batch := w.drainReady([]publishRequest{<-w.requests})
		w.finish(batch, errPublisherClosed)
	}
}

func (w *publishBatchWorker) run() {
	defer func() {
		if w.timer != nil {
			w.timer.Stop()
		}
		w.acks.Wait()
		close(w.done)
	}()
	for {
		batch, ok := w.nextBatch()
		if !ok {
			return
		}
		w.publish(batch)
	}
}

func (w *publishBatchWorker) nextBatch() ([]publishRequest, bool) {
	select {
	case <-w.stop:
		return nil, false
	default:
	}
	select {
	case <-w.stop:
		return nil, false
	case first := <-w.requests:
		return w.collectBatch(first)
	}
}

var publishCollectStage = monitor.NewStage("nats.publish.collect")

func (w *publishBatchWorker) collectBatch(first publishRequest) ([]publishRequest, bool) {
	started := time.Now()
	var batch []publishRequest
	select {
	case batch = <-w.spare:
	default:
		batch = make([]publishRequest, 1, min(w.batchSize, defaultPublishBatchSize))
	}
	batch[0] = first
	batch, ok := w.gather(w.drainReady(batch), started)
	w.lastDispatch = time.Now()
	publishCollectStage.Observe(w.lastDispatch.Sub(started), !ok)
	return batch, ok
}

func (w *publishBatchWorker) gather(batch []publishRequest, started time.Time) ([]publishRequest, bool) {
	if len(batch) == w.batchSize {
		return batch, true
	}
	if wait := w.collectionWindow(started, batch); wait > 0 {
		w.armWindowTimer(wait)
		return w.collectUntilReady(batch, w.timer.C, nil)
	}
	if !w.slotGated() {
		return batch, true
	}
	return w.collectUntilReady(batch, nil, w.slots)
}

func (w *publishBatchWorker) collectionWindow(started time.Time, batch []publishRequest) time.Duration {
	if w.batchWait <= 0 {
		return 0
	}
	if len(batch) == 1 && started.Sub(w.lastDispatch) >= w.batchWait {
		return 0
	}
	queued := batch[0].queuedAt
	if queued == 0 {
		return w.batchWait
	}
	return w.batchWait - max(0, time.Duration(started.UnixNano()-queued))
}

func (w *publishBatchWorker) drainReady(batch []publishRequest) []publishRequest {
	for len(batch) < w.batchSize {
		select {
		case request := <-w.requests:
			batch = append(batch, request)
		default:
			return batch
		}
	}
	return batch
}

func (w *publishBatchWorker) armWindowTimer(wait time.Duration) {
	if w.timer == nil {
		w.timer = time.NewTimer(wait)
	} else {
		w.timer.Reset(wait)
	}
}

func (w *publishBatchWorker) collectUntilReady(batch []publishRequest, window <-chan time.Time, slots chan<- struct{}) ([]publishRequest, bool) {
	for len(batch) < w.batchSize {
		select {
		case request := <-w.requests:
			batch = append(batch, request)
		case <-window:
			if !w.slotGated() {
				return batch, true
			}
			slots = w.slots
		case slots <- struct{}{}:
			w.slotHeld = true
			return batch, true
		case <-w.stop:
			w.finish(batch, errPublisherClosed)
			return nil, false
		}
	}
	return batch, true
}

func (w *publishBatchWorker) slotGated() bool {
	if w.owner == nil || w.slots == nil {
		return false
	}
	switch w.wire {

	case wireAtomic:
		return w.overlapCommit
	case wireFast:
		return false
	default:
		return true
	}
}

func (w *publishBatchWorker) takeSlot(held bool) {
	if !held {
		w.slots <- struct{}{}
	}
}

func (w *publishBatchWorker) dropSlot(held bool) {
	if held {
		<-w.slots
	}
}

var cohortStats struct{ cohorts, messages atomic.Uint64 }

func CohortStats() (cohorts, messages uint64) {
	return cohortStats.cohorts.Load(), cohortStats.messages.Load()
}

func (w *publishBatchWorker) publish(batch []publishRequest) {
	held := w.slotHeld
	w.slotHeld = false
	if w.slotGated() {
		w.takeSlot(held)
		held = true
	}
	batch = w.readyToPublish(batch)
	if len(batch) == 0 {
		w.dropSlot(held)
		return
	}
	cohortStats.cohorts.Add(1)
	cohortStats.messages.Add(uint64(len(batch)))
	switch cohortWire(w.wire, len(batch)) {
	case wireAtomic:
		w.publishAtomicCohort(batch, held)
	case wireFast:
		w.dropSlot(held)
		w.finishFast(batch, w.publishFast(batch))
	default:
		w.publishAsync(batch, held)
	}
}

func (w *publishBatchWorker) ackTimer(wait time.Duration) *time.Timer {
	if timer, ok := w.ackTimers.Get().(*time.Timer); ok {
		timer.Reset(wait)
		return timer
	}
	return time.NewTimer(wait)
}

func (w *publishBatchWorker) putAckTimer(timer *time.Timer) {
	timer.Stop()
	w.ackTimers.Put(timer)
}

func (w *publishBatchWorker) recycleBatch(batch []publishRequest) {
	clear(batch)
	select {
	case w.spare <- batch[:1]:
	default:
	}
}

func (w *publishBatchWorker) finish(batch []publishRequest, err error) {
	w.settle(batch, err)
	w.recycleBatch(batch)
}

func (w *publishBatchWorker) settle(batch []publishRequest, err error) {
	if len(batch) == 0 {
		return
	}
	w.owner.completeBatch(batch, err)
	for i := range batch {
		if batch[i].confirmed != nil {
			batch[i].confirmed <- err
		}
		// After a failure nats.go still owns the envelope and may re-send it.
		if err != nil {
			continue
		}
		batch[i].msg.Subject = ""
		batch[i].msg.Data = nil
		wireMsgPool.Put(batch[i].msg)
	}

}
