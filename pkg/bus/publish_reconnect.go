// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"time"

	"github.com/nats-io/nats.go"
)

func (w *publishBatchWorker) readyToPublish(batch []publishRequest) []publishRequest {
	if w.owner.nc == nil {
		return batch
	}
	for len(batch) > 0 {
		earliest := batch[0].dispatchBy
		for i := 1; i < len(batch); i++ {
			earliest = min(earliest, batch[i].dispatchBy)
		}
		now := time.Now().UnixNano()
		if earliest <= now {
			batch = w.removeExpired(batch, now)
			continue
		}
		if w.owner.nc.IsConnected() {
			return batch
		}
		if err := w.waitForConnection(earliest); err != nil {
			w.finish(batch, err)
			return nil
		}
	}
	return nil
}

func (w *publishBatchWorker) removeExpired(batch []publishRequest, now int64) []publishRequest {
	ready := batch[:0]
	for i := 0; i < len(batch); {
		if batch[i].dispatchBy <= now {
			first := i
			for i < len(batch) && batch[i].dispatchBy <= now {
				i++
			}
			w.settle(batch[first:i], context.DeadlineExceeded)
			continue
		}
		ready = append(ready, batch[i])
		i++
	}
	clear(batch[len(ready):])
	if len(ready) == 0 {
		w.recycleBatch(batch)
	}
	return ready
}

func (w *publishBatchWorker) waitForConnection(deadline int64) error {
	nc := w.owner.nc
	changes := nc.StatusChanged(nats.CONNECTED, nats.CLOSED)
	defer nc.RemoveStatusListener(changes)
	timer := time.NewTimer(time.Until(time.Unix(0, deadline)))
	defer timer.Stop()
	for !nc.IsConnected() {
		if nc.IsClosed() {
			return nats.ErrConnectionClosed
		}
		select {
		case <-changes:
		case <-timer.C:
			return nil
		case <-w.owner.closing:
			return errPublisherClosed
		}
	}
	return nil
}
