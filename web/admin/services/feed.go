// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"ItsBagelBot/pkg/bus"
)

const (
	feedCapacity     = 500
	feedPayloadLimit = 240
	feedHistoryAge   = 5 * time.Minute
	feedTimeLayout   = "2006-01-02T15:04:05.000Z"
	feedWatchEvery   = time.Second
)

var (
	feedUpTokens   = []string{"up", "online", "connected", "ready", "ok", "bound"}
	feedDownTokens = []string{"down", "offline", "lost", "disconnected", "degraded", "error", "failed"}
)

type FeedEvent struct {
	ID      int64  `json:"id"`
	At      string `json:"at"`
	Subject string `json:"subject"`
	Label   string `json:"label"`
	Tone    string `json:"tone"`
	Payload string `json:"payload"`
}

type FeedMessage struct {
	Name string
	ID   string
	Data any
}

type feedRecord struct {
	at, subject, label, tone, payload string
}

type feedKey struct{ subject, payload string }

func (r feedRecord) key() feedKey { return feedKey{r.subject, r.payload} }

type feedRing[T any] struct {
	entries []T
	next    int
}

func (r *feedRing[T]) add(value T) {
	if len(r.entries) < feedCapacity {
		r.entries = append(r.entries, value)
	} else {
		r.entries[r.next] = value
	}
	r.next = (r.next + 1) % feedCapacity
}

func (r *feedRing[T]) values() []T {
	ordered := make([]T, 0, len(r.entries))
	ordered = append(ordered, r.entries[r.next:]...)
	return append(ordered, r.entries[:r.next]...)
}

type feedQueue struct {
	mu       sync.Mutex
	messages []FeedMessage
	closed   bool
	wake     chan struct{}
}

func newFeedQueue() *feedQueue { return &feedQueue{wake: make(chan struct{}, 1)} }

func (q *feedQueue) push(message FeedMessage) {
	q.mu.Lock()
	q.messages = append(q.messages, message)
	q.mu.Unlock()
	q.signal()
}

func (q *feedQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.signal()
}

func (q *feedQueue) signal() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *feedQueue) take() ([]FeedMessage, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	messages := q.messages
	q.messages = nil
	return messages, q.closed
}

func (q *feedQueue) next(ctx context.Context) ([]FeedMessage, bool, error) {
	for {
		messages, closed := q.take()
		if len(messages) > 0 || closed {
			return messages, closed, nil
		}
		select {
		case <-q.wake:
		case <-ctx.Done():
			return nil, false, ctx.Err()
		}
	}
}

type feedHistory struct {
	generation string
	mu         sync.Mutex
	events     feedRing[FeedEvent]
	listeners  map[*feedQueue]struct{}
	pending    *feedRing[feedRecord]
	sequence   int64
}

func newFeedHistory() *feedHistory {
	return &feedHistory{generation: uuid.NewString(), listeners: map[*feedQueue]struct{}{}, pending: &feedRing[feedRecord]{}}
}

func unrecordedLive(replay, live []feedRecord) []feedRecord {
	overlap := map[feedKey]int{}
	for _, record := range replay {
		overlap[record.key()]++
	}
	return slices.DeleteFunc(slices.Clone(live), func(record feedRecord) bool {
		if overlap[record.key()] == 0 {
			return false
		}
		overlap[record.key()]--
		return true
	})
}

func feedPreview(payload string) string {
	text := strings.TrimSpace(payload)
	if runes := []rune(text); len(runes) > feedPayloadLimit {
		return string(runes[:feedPayloadLimit]) + "…"
	}
	return text
}

func (h *feedHistory) seed(load func() ([]feedRecord, error), log *zap.Logger) {
	replay, err := load()
	if err != nil {
		log.Warn("admin event history unavailable", zap.Error(err))
		replay = nil
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	live := h.pending.values()
	h.pending = nil
	for _, record := range slices.Concat(replay, unrecordedLive(replay, live)) {
		h.addLocked(record)
	}
}

func (h *feedHistory) add(record feedRecord) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pending != nil {
		h.pending.add(record)
		return
	}
	h.addLocked(record)
}

func (h *feedHistory) addLocked(record feedRecord) {
	h.sequence++
	event := FeedEvent{
		ID: h.sequence, At: record.at, Subject: record.subject, Label: record.label,
		Tone: record.tone, Payload: feedPreview(record.payload),
	}
	h.events.add(event)
	for queue := range h.listeners {
		queue.push(FeedMessage{Name: "feed", Data: event})
	}
}

func (h *feedHistory) listen() *feedQueue {
	queue := newFeedQueue()
	h.mu.Lock()
	defer h.mu.Unlock()
	h.listeners[queue] = struct{}{}
	snapshot := h.events.values()
	slices.Reverse(snapshot)
	queue.push(FeedMessage{Name: "history", ID: h.generation, Data: snapshot})
	return queue
}

func (h *feedHistory) unlisten(queue *feedQueue) {
	h.mu.Lock()
	delete(h.listeners, queue)
	h.mu.Unlock()
}

func (h *feedHistory) disconnect() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for queue := range h.listeners {
		queue.close()
	}
	clear(h.listeners)
}

func feedTone(subject string) string {
	last := subject[strings.LastIndexByte(subject, '.')+1:]
	switch {
	case slices.Contains(feedUpTokens, last):
		return "up"
	case slices.Contains(feedDownTokens, last):
		return "down"
	default:
		return "neutral"
	}
}

func decodeFeed(prefix string, message bus.StatusMessage) feedRecord {
	label := message.Subject
	if trimmed, found := strings.CutPrefix(label, prefix+"."); found {
		label = trimmed
	}
	return feedRecord{
		at:      message.At.UTC().Format(feedTimeLayout),
		subject: message.Subject,
		label:   label,
		tone:    feedTone(message.Subject),
		payload: string(message.Data),
	}
}

type feedStart struct {
	done    chan struct{}
	history *feedHistory
	sub     *bus.StatusSubscription
	err     error
	once    sync.Once
	stopped chan struct{}
}

func (s *feedStart) closed() bool {
	select {
	case <-s.done:
		return s.err == nil && !s.sub.Active()
	default:
		return false
	}
}

type feedHub struct {
	hub    *bus.Hub
	log    *zap.Logger
	prefix string

	mu     sync.Mutex
	active *feedStart
}

func newFeedHub(hub *bus.Hub, log *zap.Logger, prefix string) *feedHub {
	return &feedHub{hub: hub, log: log, prefix: prefix}
}

func (f *feedHub) run(ctx context.Context, start *feedStart) {
	defer close(start.done)
	history := newFeedHistory()
	startedAt := time.Now()
	sub, err := f.hub.SubscribeStatus(f.prefix, func(message bus.StatusMessage) { history.add(decodeFeed(f.prefix, message)) })
	if err != nil {
		start.err = err
		return
	}
	start.sub = sub
	var seeded sync.WaitGroup
	seeded.Go(func() { history.seed(f.replay(ctx, startedAt), f.log) })
	start.err = f.hub.FlushStatus(ctx)
	seeded.Wait()
	start.history = history
	if start.err == nil {
		go f.watch(start)
	}
}

func (f *feedHub) watch(start *feedStart) {
	ticker := time.NewTicker(feedWatchEvery)
	defer ticker.Stop()
	for {
		select {
		case <-start.stopped:
			return
		case <-ticker.C:
			if !start.sub.Active() {
				f.release(start)
				return
			}
		}
	}
}

func (f *feedHub) replay(ctx context.Context, startedAt time.Time) func() ([]feedRecord, error) {
	return func() ([]feedRecord, error) {
		messages, err := f.hub.ReplayStatus(ctx, f.prefix, startedAt.Add(-feedHistoryAge))
		if err != nil {
			return nil, err
		}
		records := make([]feedRecord, len(messages))
		for i, message := range messages {
			records[i] = decodeFeed(f.prefix, message)
		}
		return records, nil
	}
}

func (f *feedHub) release(start *feedStart) {
	start.once.Do(func() {
		close(start.stopped)
		f.mu.Lock()
		if f.active == start {
			f.active = nil
		}
		f.mu.Unlock()
		if start.sub != nil {
			start.sub.Stop()
		}
		if start.history != nil {
			start.history.disconnect()
		}
	})
}

func (f *feedHub) history(ctx context.Context) (*feedHistory, error) {
	f.mu.Lock()
	start := f.active
	if start != nil && start.closed() {
		go f.release(start)
		start = nil
	}
	if start == nil {
		start = &feedStart{done: make(chan struct{}), stopped: make(chan struct{})}
		f.active = start
		go f.run(context.WithoutCancel(ctx), start)
	}
	f.mu.Unlock()

	select {
	case <-start.done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if start.err != nil {
		f.release(start)
		return nil, start.err
	}
	return start.history, nil
}

func (s *Services) StreamFeed(ctx context.Context, send func(FeedMessage) error) error {
	history, err := s.Ingress.feed.history(ctx)
	if err != nil {
		s.Log.Warn("admin event stream unavailable", zap.Error(err))
		return send(FeedMessage{Name: "unavailable"})
	}
	queue := history.listen()
	defer history.unlisten(queue)
	for {
		messages, closed, err := queue.next(ctx)
		if err != nil {
			return nil
		}
		if err := sendAll(send, messages); err != nil {
			return err
		}
		if closed {
			return nil
		}
	}
}

func sendAll(send func(FeedMessage) error, messages []FeedMessage) error {
	for _, message := range messages {
		if err := send(message); err != nil {
			return err
		}
	}
	return nil
}
