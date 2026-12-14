// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

type CoreQueue struct {
	NC      *nats.Conn
	Subject string
	Queue   string
}

type CoreSubscription struct {
	queue     CoreQueue
	dispatch  func(*nats.Msg)
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
	confirmed atomic.Uint64
}

func QueueSubscribeCore[T any](ctx context.Context, queue CoreQueue, handle func(string, T)) (*CoreSubscription, error) {
	if !queue.NC.Opts.PermissionErrOnSubscribe {
		return nil, errors.New("bus: core queue requires subscription permission reporting")
	}
	ctx, cancel := context.WithCancel(ctx)
	s := &CoreSubscription{queue: queue, ctx: ctx, cancel: cancel, done: make(chan struct{})}
	s.dispatch = func(msg *nats.Msg) {
		var body T
		if codec.Unmarshal(msg.Data, &body) == nil {
			handle(msg.Subject, body)
		}
	}
	go s.run()
	return s, nil
}

func (s *CoreSubscription) Ready() bool {
	if s.ctx.Err() != nil || !s.queue.NC.IsConnected() {
		return false
	}
	return s.confirmed.Load() == s.queue.NC.Stats().Reconnects+1
}

func (s *CoreSubscription) Done() <-chan struct{} { return s.done }

func (s *CoreSubscription) Close() {
	s.cancel()
	<-s.done
}

func (s *CoreSubscription) run() {
	defer close(s.done)
	defer s.cancel()
	const base = 100 * time.Millisecond
	delay := base
	for s.ctx.Err() == nil && !s.queue.NC.IsClosed() {
		bound, err := s.listen()
		if bound {
			delay = base
		}
		if s.ctx.Err() != nil || s.queue.NC.IsClosed() {
			return
		}
		wait := delay + rand.N(delay)
		zap.L().Warn("retrying core subscription", zap.String("subject", s.queue.Subject), zap.String("queue", s.queue.Queue), zap.Error(err), zap.Duration("retry_in", wait))
		sleepOrDone(s.ctx, wait)
		delay = min(2*delay, 5*time.Second)
	}
}

func (s *CoreSubscription) listen() (bool, error) {
	nc := s.queue.NC
	sub, err := nc.QueueSubscribeSync(s.queue.Subject, s.queue.Queue)
	if err != nil {
		return false, err
	}
	for s.ctx.Err() == nil && err == nil {
		err = s.readWindow(sub)
	}
	bound := s.confirmed.Swap(0) != 0
	_ = sub.Unsubscribe()
	if errors.Is(err, nats.ErrMaxSubscriptionsExceeded) {
		_ = nc.ForceReconnect()
	}
	return bound, err
}

func (s *CoreSubscription) readWindow(sub *nats.Subscription) error {
	nc := s.queue.NC
	if nc.IsClosed() {
		return nats.ErrConnectionClosed
	}
	if !nc.IsConnected() {
		sleepOrDone(s.ctx, 100*time.Millisecond)
		return s.ctx.Err()
	}
	generation := nc.Stats().Reconnects + 1
	if generation == s.confirmed.Load() {
		return s.read(sub, generation, 100*time.Millisecond)
	}
	if err := s.flush(); err != nil {
		return err
	}
	return s.read(sub, generation, 0)
}

func (s *CoreSubscription) flush() error {
	nc := s.queue.NC
	ctx, cancel := context.WithTimeout(s.ctx, 2*time.Second)
	defer cancel()
	if err := nc.FlushWithContext(ctx); err != nil {
		return err
	}
	// A successful PONG can follow an ACL denial. NextMsg checks the subscription's stored error.
	if errors.Is(nc.LastError(), nats.ErrMaxSubscriptionsExceeded) {
		return nats.ErrMaxSubscriptionsExceeded
	}
	return nil
}

func (s *CoreSubscription) read(sub *nats.Subscription, generation uint64, wait time.Duration) error {
	// Only NextMsg listens for permission errors while blocked on an idle queue.
	msg, err := sub.NextMsg(wait)
	if errors.Is(err, nats.ErrSlowConsumer) {
		return nil
	}
	if err != nil && !errors.Is(err, nats.ErrTimeout) {
		return err
	}
	if s.ctx.Err() != nil {
		return s.ctx.Err()
	}
	s.confirmed.Store(generation)
	if msg != nil {
		s.dispatch(msg)
	}
	return nil
}
