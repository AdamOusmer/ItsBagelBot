// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"time"
)

func (s *ValkeyLoyaltyClock) StartReconciler(ctx context.Context) {
	poll := time.NewTicker(loyaltyPollInterval)
	defer poll.Stop()
	for range loyaltyWorkers {
		go s.runLoyaltyWorker(ctx, poll.C)
	}
	reconcile := time.NewTicker(loyaltyReconcileInterval)
	defer reconcile.Stop()
	s.reconcile(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-reconcile.C:
			s.reconcile(ctx)
		}
	}
}

func (s *ValkeyLoyaltyClock) runLoyaltyWorker(ctx context.Context, poll <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-s.rearms:
			s.rearmChannel(ctx, id)
			continue
		case <-poll:
		case <-s.wake:
		}
		s.fire(ctx)
	}
}

func (s *ValkeyLoyaltyClock) rearmChannel(ctx context.Context, id uint64) {
	rearmCtx, cancel := context.WithTimeout(ctx, loyaltyRearmTimeout)
	defer cancel()
	s.Arm(rearmCtx, id)
}
