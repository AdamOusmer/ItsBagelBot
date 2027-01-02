// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package channelruntime

import (
	"context"
	"slices"
)

type admissionBatch struct {
	ready   chan struct{}
	waiters int
	cancel  context.CancelFunc
	current Snapshot
	err     error
}

func (c *Client) enqueue(id uint64) *admissionBatch {
	c.mu.Lock()
	defer c.mu.Unlock()
	batch, reading := c.pending[id]
	if !reading {
		c.pending[id] = nil
		return nil
	}
	if batch == nil {
		batch = &admissionBatch{ready: make(chan struct{})}
		c.pending[id] = batch
	}
	batch.waiters++
	return batch
}

func (c *Client) advance(id uint64) {
	c.mu.Lock()
	batch := c.pending[id]
	if batch == nil || batch.waiters == 0 {
		delete(c.pending, id)
		c.mu.Unlock()
		return
	}
	// Seal before reading the primary or a later caller could bypass a new ban.
	c.pending[id] = nil
	ctx, cancel := context.WithCancel(context.Background())
	batch.cancel = cancel
	c.mu.Unlock()

	go func() {
		defer cancel()
		batch.current, batch.err = c.read(ctx, id)
		close(batch.ready)
	}()
}

func (c *Client) await(ctx context.Context, batch *admissionBatch) (Snapshot, error) {
	select {
	case <-ctx.Done():
		c.mu.Lock()
		batch.waiters--
		remaining, cancel := batch.waiters, batch.cancel
		c.mu.Unlock()
		if remaining == 0 && cancel != nil {
			cancel()
		}
		return Snapshot{}, ctx.Err()
	case <-batch.ready:
		if err := ctx.Err(); err != nil {
			return Snapshot{}, err
		}
		current := batch.current
		current.State.OwnedSubscriptions = slices.Clone(current.State.OwnedSubscriptions)
		current.State.Retractions = slices.Clone(current.State.Retractions)
		return current, batch.err
	}
}
