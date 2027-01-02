// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"errors"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

func (s *concurrentDurableSubscriber) Healthy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for sub := range s.subs {
		if !sub.IsValid() {
			return false
		}
	}
	if s.closed || s.denials.Load() != 0 {
		return false
	}
	return s.nc.IsConnected() && !subscriptionDenied(s.nc.LastError())
}

func (s *concurrentDurableSubscriber) watchBind(ctx context.Context, owned ownedSubscription, callback nats.MsgHandler) {
watch:
	for {
		select {
		case <-ctx.Done():
			break watch
		case <-s.closeCh:
			break watch
		case <-owned.sub.StatusChanged(nats.SubscriptionClosed):
			if !s.rebind(ctx, &owned, callback) {
				break watch
			}
		}
	}
	stopSubscription(owned.sub, owned.callbacks, owned.pump)
	s.mu.Lock()
	delete(s.subs, owned.sub)
	s.mu.Unlock()
}

func (s *concurrentDurableSubscriber) rebind(ctx context.Context, owned *ownedSubscription, callback nats.MsgHandler) bool {
	for delay := 100 * time.Millisecond; ; delay = min(5*time.Second, delay*2) {
		select {
		case <-ctx.Done():
			return false
		case <-owned.callbacks.stopped():
			return false
		case <-time.After(delay + rand.N(delay/2)):
		}
		if !s.beginRegistration() {
			return false
		}
		err := s.replaceBind(owned, callback)
		s.registrations.Done()
		if err == nil {
			return true
		}
		s.log.Warn("durable subscription retry failed", zap.Error(err), zap.Duration("backoff", delay))
	}
}

func (s *concurrentDurableSubscriber) replaceBind(owned *ownedSubscription, callback nats.MsgHandler) error {
	sub, err := s.subscribe(owned.subject, callback)
	if err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.subs, owned.sub)
	owned.sub = sub
	s.subs[sub] = *owned
	s.mu.Unlock()
	s.log.Info("durable subscription restored")
	return nil
}

func subscriptionDenied(err error) bool {
	return errors.Is(err, nats.ErrPermissionViolation) && strings.Contains(err.Error(), "Subscription to ")
}

func (s *concurrentDurableSubscriber) watchPermissions() {
	previous := s.nc.ErrorHandler()
	s.nc.SetErrorHandler(func(nc *nats.Conn, sub *nats.Subscription, err error) {
		if subscriptionDenied(err) && s.denials.Add(1) == 1 {
			go s.recoverPermissions()
		}
		if previous != nil {
			previous(nc, sub, err)
		}
	})
}

func (s *concurrentDurableSubscriber) recoverPermissions() {
	for attempt := 1; ; attempt++ {
		select {
		case <-s.closeCh:
			return
		case <-time.After(busReconnectDelay(attempt)):
		}
		if !s.beginRegistration() {
			return
		}
		epoch := s.denials.Load()
		restored := s.replayBindings()
		s.registrations.Done()
		if restored && s.denials.CompareAndSwap(epoch, 0) {
			return
		}
	}
}

// NATS keeps a rejected async subscription locally valid. Reconnect replays it without duplicating the binding.
func (s *concurrentDurableSubscriber) replayBindings() bool {
	if !s.nc.IsConnected() {
		return false
	}
	changes := s.nc.StatusChanged(nats.CONNECTED, nats.CLOSED)
	defer s.nc.RemoveStatusListener(changes)
	if s.nc.ForceReconnect() != nil {
		return false
	}
	select {
	case status := <-changes:
		return status == nats.CONNECTED && s.confirmBindings()
	case <-time.After(2 * time.Second):
		return false
	}
}

func (s *concurrentDurableSubscriber) confirmBindings() bool {
	return s.nc.FlushTimeout(2*time.Second) == nil && !subscriptionDenied(s.nc.LastError())
}
