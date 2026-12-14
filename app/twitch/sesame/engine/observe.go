// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"strings"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

type ObservedEvent struct {
	BroadcasterID uint64
	Type          string
	At            time.Time
	Locale        string

	Handled    bool
	Command    string
	Actor      string
	DurationMS int
}

type Observer interface {
	Observe(ev ObservedEvent)
}

const observerQueueDepth = 256

type observerLane struct {
	obs     Observer
	flush   func()
	done    chan struct{}
	ch      chan ObservedEvent
	dropped atomic.Uint64
}

func (p *Pipeline) RegisterObserver(o Observer) {
	lane := &observerLane{obs: o}
	depth := observerQueueDepth
	if buffered, ok := o.(interface{ FlushObservations() }); ok {
		depth = 1
		lane.flush = buffered.FlushObservations
		lane.done = make(chan struct{})
	}
	lane.ch = make(chan ObservedEvent, depth)
	p.observers = append(p.observers, lane)
	go lane.run(p.log)
}

func (l *observerLane) run(log *zap.Logger) {
	defer func() {
		if r := recover(); r != nil && log != nil {
			log.Error("pipeline: observer panicked", zap.Any("panic", r))
		}
	}()
	if l.flush != nil {
		defer close(l.done)
		for range l.ch {
			l.flush()
		}
		return
	}
	for ev := range l.ch {
		l.obs.Observe(ev)
	}
}

func (l *observerLane) submit(ev ObservedEvent) {
	if l.flush != nil {
		l.obs.Observe(ev)
		select {
		case l.ch <- ObservedEvent{}:
		default:
		}
		return
	}
	select {
	case l.ch <- ev:
	default:
		l.dropped.Add(1)
	}
}

func (p *Pipeline) notifyObservers(ev ObservedEvent) {
	if len(p.observers) == 0 {
		return
	}
	ev.Type = strings.Clone(ev.Type)
	ev.Locale = strings.Clone(ev.Locale)
	ev.Command = strings.Clone(ev.Command)
	ev.Actor = strings.Clone(ev.Actor)

	for _, l := range p.observers {
		l.submit(ev)
	}
}

func (p *Pipeline) closeObservers() {
	for _, l := range p.observers {
		close(l.ch)
		if l.done != nil {
			<-l.done
		}
	}
	p.observers = nil
}
