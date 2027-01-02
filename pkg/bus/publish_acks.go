// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"errors"
	"fmt"
	"time"

	"ItsBagelBot/pkg/monitor"

	"github.com/nats-io/nats.go"
)

var publishAckStage = monitor.NewStage("nats.publish.ack")

func (w *publishBatchWorker) publishAsync(batch []publishRequest, held bool) {
	w.takeSlot(held)
	futures, err := w.startAsync(batch)
	w.acks.Add(1)
	go func() {
		defer w.acks.Done()
		defer func() { <-w.slots }()
		w.finishAsync(batch, futures, err)
	}()
}

func (w *publishBatchWorker) startAsync(batch []publishRequest) ([]nats.PubAckFuture, error) {
	var futures []nats.PubAckFuture
	select {
	case futures = <-w.futures:
	default:
		futures = make([]nats.PubAckFuture, 0, len(batch))
	}
	for _, req := range batch {
		future, err := w.js.PublishMsgAsync(req.msg)
		if err != nil {
			return futures, fmt.Errorf("bus: async publish %s: %w", req.msg.Subject, err)
		}
		futures = append(futures, future)
	}
	return futures, nil
}

func (w *publishBatchWorker) finishAsync(batch []publishRequest, futures []nats.PubAckFuture, startErr error) {
	defer w.recycleBatch(batch)
	started := time.Now()
	if startErr != nil {
		w.settle(batch[len(futures):], startErr)
	}
	failed := w.awaitAsync(batch[:len(futures)], futures)
	publishAckStage.Observe(time.Since(started), failed || startErr != nil)
	clear(futures)
	select {
	case w.futures <- futures[:0]:
	default:
	}
}

const firstAckSweep = 10 * time.Millisecond

var errAckPending = errors.New("bus: PubAck pending")

// Probe other futures if one stalls, without extending the original cohort deadline.
func (w *publishBatchWorker) awaitAsync(batch []publishRequest, futures []nats.PubAckFuture) bool {
	if len(futures) == 0 {
		return false
	}
	remaining := publishAckWait()
	deadline := time.Now().Add(remaining)
	wait := remaining
	if len(futures) > 1 {
		wait = min(remaining, firstAckSweep)
	}
	timer := w.ackTimer(wait)
	defer w.putAckTimer(timer)
	failed := false
	for {
		window := ackWindow{timer: timer, retry: wait < remaining}
		pending, rejected := w.settleReady(batch, futures, &window)
		failed = failed || rejected
		if pending == 0 {
			return failed
		}
		batch, futures = batch[:pending], futures[:pending]
		remaining = time.Until(deadline)
		wait = min(wait*2, remaining)
		timer.Reset(wait)
	}
}

func acknowledged(future nats.PubAckFuture) bool {
	select {
	case <-future.Ok():
		return true
	default:
		return false
	}
}

func (w *publishBatchWorker) settleReady(batch []publishRequest, futures []nats.PubAckFuture, window *ackWindow) (pending int, failed bool) {
	first := 0
	for i, future := range futures {
		if i > first && acknowledged(future) {
			continue
		}
		w.settle(batch[first:i], nil)
		first = i
		err := window.await(future)
		if err == nil {
			continue
		}
		first = i + 1
		if err == errAckPending {
			batch[pending], futures[pending] = batch[i], future
			pending++
			continue
		}
		w.settle(batch[i:i+1], err)
		failed = true
	}
	w.settle(batch[first:], nil)
	return pending, failed
}

type ackWindow struct {
	timer   *time.Timer
	expired bool
	retry   bool
}

func (a *ackWindow) await(future nats.PubAckFuture) error {
	ack, reject := future.Ok(), future.Err()
	if !a.expired {
		select {
		case <-ack:
			return nil
		case err := <-reject:
			return err
		case <-a.timer.C:
			a.expired = true
		}
	}
	return a.poll(ack, reject)
}

func (a *ackWindow) poll(ack <-chan *nats.PubAck, reject <-chan error) error {
	select {
	case <-ack:
		return nil
	case err := <-reject:
		return err
	default:
	}
	if a.retry {
		return errAckPending
	}
	return nats.ErrAsyncPublishTimeout
}
