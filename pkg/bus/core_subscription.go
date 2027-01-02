// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/health"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

type CoreQueue struct {
	URL     string
	Connect func(string) (*nats.Conn, error)
	Subject string
	Queue   string
}

type CoreSubscription struct {
	nc        *nats.Conn
	queue     CoreQueue
	log       *zap.Logger
	dispatch  func(*nats.Msg)
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
	confirmed atomic.Uint64
}

func QueueSubscribeCore[T any](ctx context.Context, queue CoreQueue, handle func(string, T)) (*CoreSubscription, error) {
	// Subscription-limit errors have no subject, so the queue must own its connection.
	nc, err := queue.Connect(queue.URL)
	if err != nil {
		return nil, err
	}
	if !nc.Opts.PermissionErrOnSubscribe {
		nc.Close()
		return nil, errors.New("bus: core queue requires subscription permission reporting")
	}
	ctx, cancel := context.WithCancel(ctx)
	s := &CoreSubscription{
		nc: nc, queue: queue, ctx: ctx, cancel: cancel, done: make(chan struct{}),
		log: zap.L().With(zap.String("subject", queue.Subject), zap.String("queue", queue.Queue)),
	}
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
	if s.ctx.Err() != nil || !s.nc.IsConnected() {
		return false
	}
	return s.confirmed.Load() == s.nc.Stats().Reconnects+1
}

func (s *CoreSubscription) Check(name string) health.Check {
	heartbeat := health.NATS(name, s.nc)
	return health.Check{Name: name, Probe: func(ctx context.Context) error {
		if err := heartbeat.Probe(ctx); err != nil {
			return err
		}
		if !s.Ready() {
			return errors.New("core subscription not confirmed")
		}
		return nil
	}}
}

func (s *CoreSubscription) Done() <-chan struct{} { return s.done }

func (s *CoreSubscription) Close() {
	s.cancel()
	<-s.done
}

func (s *CoreSubscription) run() {
	defer close(s.done)
	defer s.cancel()
	defer s.nc.Close()
	const base = 100 * time.Millisecond
	delay := base
	for s.ctx.Err() == nil && !s.nc.IsClosed() {
		bound, err := s.listen()
		if bound {
			delay = base
		}
		if s.ctx.Err() != nil || s.nc.IsClosed() {
			return
		}
		wait := delay + rand.N(delay)
		s.log.Warn("retrying core subscription", zap.Error(err), zap.Duration("retry_in", wait))
		_ = utils.Sleep(s.ctx, wait)
		delay = min(2*delay, 5*time.Second)
	}
}

func (s *CoreSubscription) listen() (bool, error) {
	nc := s.nc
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
	nc := s.nc
	switch nc.Status() {
	case nats.CLOSED:
		return nats.ErrConnectionClosed
	case nats.CONNECTED:
		return s.receive(sub)
	default:
		_ = utils.Sleep(s.ctx, 100*time.Millisecond)
		return s.ctx.Err()
	}
}

func (s *CoreSubscription) receive(sub *nats.Subscription) error {
	generation := s.nc.Stats().Reconnects + 1
	if generation == s.confirmed.Load() {
		return s.read(sub, generation, 100*time.Millisecond)
	}
	err := s.flush()
	if s.ctx.Err() != nil {
		return s.ctx.Err()
	}
	if err != nil {
		s.log.Warn("retrying core subscription flush", zap.Error(err))
		_ = utils.Sleep(s.ctx, 100*time.Millisecond)
		return nil
	}
	if errors.Is(s.nc.LastError(), nats.ErrMaxSubscriptionsExceeded) {
		return nats.ErrMaxSubscriptionsExceeded
	}
	return s.read(sub, generation, 0)
}

func (s *CoreSubscription) flush() error {
	ctx, cancel := context.WithTimeout(s.ctx, 2*time.Second)
	defer cancel()
	return s.nc.FlushWithContext(ctx)
}

func (s *CoreSubscription) read(sub *nats.Subscription, generation uint64, wait time.Duration) error {
	// Only NextMsg listens for permission errors while blocked on an idle queue.
	msg, err := sub.NextMsg(wait)
	if errors.Is(err, nats.ErrSlowConsumer) {
		dropped, _ := sub.Dropped()
		s.log.Warn("core subscription dropped messages", zap.Int("total_dropped", dropped))
		return nil
	}
	if err != nil && !errors.Is(err, nats.ErrTimeout) {
		return err
	}
	if wait == 0 {
		s.confirmed.Store(generation)
	}
	if msg != nil {
		s.dispatch(msg)
	}
	return nil
}
