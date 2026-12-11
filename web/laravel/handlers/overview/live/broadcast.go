// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package live

import (
	"context"
	"sync"
	"time"

	"go.laravel.com/web"
)

type Frame func(ctx context.Context, key string) (string, error)

type Subscriber struct {
	mu    sync.Mutex
	queue []web.Event
	wake  chan struct{}
}

func NewSubscriber() *Subscriber { return &Subscriber{wake: make(chan struct{}, 1)} }

func (s *Subscriber) Push(event web.Event) {
	s.mu.Lock()
	s.queue = append(s.queue, event)
	s.mu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Subscriber) Queued() []web.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]web.Event(nil), s.queue...)
}

func (s *Subscriber) flush(send func(web.Event) error) error {
	s.mu.Lock()
	queued := s.queue
	s.queue = nil
	s.mu.Unlock()
	for _, event := range queued {
		if err := send(event); err != nil {
			return err
		}
	}
	return nil
}

func (s *Subscriber) Serve(ctx context.Context, send func(web.Event) error) error {
	if err := s.flush(send); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-s.wake:
			if err := s.flush(send); err != nil {
				return err
			}
		}
	}
}

type channel struct {
	sinks    map[*Subscriber]struct{}
	lastText []string
	seen     []bool
	busy     []bool
	stop     chan struct{}
}

func (ch *channel) repeats(i int, text string) bool {
	return ch.seen[i] && text == ch.lastText[i]
}

type Config struct {
	Name      string
	Interval  time.Duration
	Unchanged string
}

type Broadcast struct {
	config Config
	frames []Frame

	mu       sync.Mutex
	channels map[string]*channel
}

func NewBroadcast(config Config, frames ...Frame) *Broadcast {
	return &Broadcast{config: config, frames: frames, channels: map[string]*channel{}}
}

func (b *Broadcast) event(text string) web.Event { return web.Event{Name: b.config.Name, Data: text} }

func (b *Broadcast) newChannel(key string) *channel {
	n := len(b.frames)
	ch := &channel{sinks: map[*Subscriber]struct{}{}, lastText: make([]string, n), seen: make([]bool, n), busy: make([]bool, n), stop: make(chan struct{})}
	go b.run(key, ch)
	return ch
}

func (b *Broadcast) run(key string, ch *channel) {
	ticker := time.NewTicker(b.config.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			b.tick(key, ch)
		case <-ch.stop:
			return
		}
	}
}

func (b *Broadcast) tick(key string, ch *channel) {
	for i := range b.frames {
		go b.produce(key, ch, i)
	}
}

func (b *Broadcast) claim(ch *channel, i int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch.busy[i] {
		return false
	}
	ch.busy[i] = true
	return true
}

func (b *Broadcast) chunk(ch *channel, i int, text string) string {
	if b.config.Unchanged != "" && ch.repeats(i, text) {
		return b.config.Unchanged
	}
	ch.lastText[i], ch.seen[i] = text, true
	return text
}

func (b *Broadcast) produce(key string, ch *channel, i int) {
	if !b.claim(ch, i) {
		return
	}
	text, err := b.frames[i](context.Background(), key)
	b.mu.Lock()
	defer b.mu.Unlock()
	ch.busy[i] = false
	if err != nil {
		return
	}
	event := b.event(b.chunk(ch, i, text))
	for sink := range ch.sinks {
		sink.Push(event)
	}
}

func (b *Broadcast) Subscribe(key string, sink *Subscriber) func() {
	b.mu.Lock()
	ch, existing := b.channels[key]
	if !existing {
		ch = b.newChannel(key)
		b.channels[key] = ch
	}
	for i, text := range ch.lastText {
		if ch.seen[i] {
			sink.Push(b.event(text))
		}
	}
	ch.sinks[sink] = struct{}{}
	b.mu.Unlock()
	if !existing {
		b.tick(key, ch)
	}
	return func() { b.unsubscribe(key, ch, sink) }
}

func (b *Broadcast) unsubscribe(key string, ch *channel, sink *Subscriber) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := ch.sinks[sink]; !ok {
		return
	}
	delete(ch.sinks, sink)
	if len(ch.sinks) > 0 {
		return
	}
	close(ch.stop)
	if b.channels[key] == ch {
		delete(b.channels, key)
	}
}
