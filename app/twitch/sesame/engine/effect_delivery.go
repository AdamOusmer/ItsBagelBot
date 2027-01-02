// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"sync"
	"time"

	"ItsBagelBot/pkg/bus"
)

type effectDelivery struct {
	mu           sync.Mutex
	ctx          context.Context
	local        bool
	confirmUntil time.Time
}

func (d *effectDelivery) sourceExpired() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.local || bus.DeliverySourceExpired(d.ctx)
}

func (d *effectDelivery) alive() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.local {
		return false
	}
	if !d.confirmUntil.IsZero() {
		return time.Now().Before(d.confirmUntil)
	}
	return bus.DeliveryAlive(d.ctx)
}

func (d *effectDelivery) compact() {
	d.mu.Lock()
	d.ctx, d.local = nil, true
	d.mu.Unlock()
}

func (d *effectDelivery) hold() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.local {
		return
	}
	if retention := bus.DeliveryEffectRetention(d.ctx); retention > 0 {
		d.confirmUntil = time.Now().Add(retention)
	}
	bus.HoldDelivery(d.ctx)
}
