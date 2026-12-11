// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package live

import (
	"sync"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/fabric"
)

var invalidate = web.Event{Name: "invalidate", Data: "1"}

type Hub struct {
	attach sync.Once
	mu     sync.Mutex
	boards map[string]map[*Subscriber]struct{}
}

func NewHub() *Hub { return &Hub{boards: map[string]map[*Subscriber]struct{}{}} }

func (h *Hub) Subscribe(boardID string, sink *Subscriber) func() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.boards[boardID] == nil {
		h.boards[boardID] = map[*Subscriber]struct{}{}
	}
	h.boards[boardID][sink] = struct{}{}
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.boards[boardID], sink)
		if len(h.boards[boardID]) == 0 {
			delete(h.boards, boardID)
		}
	}
}

func (h *Hub) Publish(boardID string) {
	h.mu.Lock()
	sinks := make([]*Subscriber, 0, len(h.boards[boardID]))
	for sink := range h.boards[boardID] {
		sinks = append(sinks, sink)
	}
	h.mu.Unlock()
	for _, sink := range sinks {
		sink.Push(invalidate)
	}
}

func (h *Hub) Observe(f *fabric.Fabric) {
	h.attach.Do(func() { f.OnApplied(func(e fabric.Applied) { h.Publish(e.ID) }) })
}
