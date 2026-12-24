// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strings"
	"sync/atomic"
	"time"

	"ItsBagelBot/internal/domain/event/eventsub"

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

const (
	observerQueueDepth    = 256
	observerFlushInterval = time.Second
)

type observerLane struct {
	obs          Observer
	answeredOnly bool
	summary      bool
	flush        func()
	dirty        atomic.Bool
	done         chan struct{}
	ch           chan ObservedEvent
	dropped      atomic.Uint64
}

func (p *Pipeline) RegisterObserver(o Observer) {
	lane := &observerLane{obs: o}
	if selective, ok := o.(interface{ AnsweredCommandsOnly() bool }); ok {
		lane.answeredOnly = selective.AnsweredCommandsOnly()
	}
	depth := observerQueueDepth
	if buffered, ok := o.(interface{ FlushObservations() }); ok {
		depth = 1
		lane.flush = buffered.FlushObservations
		lane.done = make(chan struct{})
	}
	if opt, ok := o.(interface{ SummaryOnly() bool }); ok {
		lane.summary = opt.SummaryOnly()
	}
	lane.ch = make(chan ObservedEvent, depth)
	p.observers = append(p.observers, lane)
	go lane.run(p.log)
}

func (l *observerLane) run(log *zap.Logger) {
	if l.done != nil {
		defer close(l.done)
	}
	if l.flush != nil {
		l.runBuffered(log)
		return
	}
	for ev := range l.ch {
		l.observe(ev, log)
	}
}

func (l *observerLane) runBuffered(log *zap.Logger) {
	timer := time.NewTimer(observerFlushInterval)
	defer timer.Stop()
	for range l.ch {
		timer.Reset(observerFlushInterval)
		select {
		case <-timer.C:
		case <-l.ch:
		}
		l.flushPending(log)
	}
}

func recoverObserver(log *zap.Logger) {
	if r := recover(); r != nil && log != nil {
		log.Error("pipeline: observer panicked", zap.Any("panic", r))
	}
}

func (l *observerLane) flushPending(log *zap.Logger) {
	if l.dirty.Swap(false) {
		defer recoverObserver(log)
		l.flush()
	}
}

func (l *observerLane) observe(ev ObservedEvent, log *zap.Logger) {
	defer recoverObserver(log)
	l.obs.Observe(ev)
}

func (l *observerLane) submit(ev ObservedEvent, log *zap.Logger) {
	if l.flush != nil {
		l.observe(ev, log)
		if !l.dirty.Swap(true) {
			l.ch <- ObservedEvent{}
		}
		return
	}
	select {
	case l.ch <- ev:
	default:
		l.dropped.Add(1)
	}
}

func (ev ObservedEvent) AnsweredCommand() bool {
	return ev.Handled && ev.Command != ""
}

func observationType(kind string) string {
	if kind == eventsub.ChatMessage {
		return eventsub.ChatMessage
	}
	return strings.Clone(kind)
}

func (p *Pipeline) notifyObservers(ctx context.Context, state *emitState, started time.Time) {
	if len(p.observers) == 0 {
		return
	}
	c := state.mctx
	summary := ObservedEvent{
		BroadcasterID: c.BroadcasterID, Type: observationType(state.env.Type), At: started,
		Handled: c.CommandAnswered, Command: strings.Clone(c.Command), DurationMS: int(time.Since(started).Milliseconds()),
	}
	var detailed ObservedEvent
	ready := false
	for _, l := range p.observers {
		if l.answeredOnly && !summary.AnsweredCommand() {
			continue
		}
		if l.summary {
			l.submit(summary, p.log)
			continue
		}
		if !ready {
			detailed = summary
			detailed.Locale = strings.Clone(p.observerLocale(ctx, c))
			detailed.Actor = strings.Clone(state.env.ChatterUserName)
			ready = true
		}
		l.submit(detailed, p.log)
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
