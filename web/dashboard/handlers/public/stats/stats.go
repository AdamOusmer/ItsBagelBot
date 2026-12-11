// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package stats

import (
	"context"
	"strconv"
	"sync"
	"time"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"

	"ItsBagelBot/web/dashboard/services"
)

const (
	botScopeUser   = "0"
	counterMessage = "messages_processed"
	counterEvent   = "events_processed"
	sampleEvery    = time.Second
	rateNow        = 5 * time.Second
	rateAvg        = 60 * time.Second
	minSpanMs      = 1000
)

type Stats struct {
	MessagesTotal string   `json:"messages_total"`
	EventsTotal   string   `json:"events_total"`
	SampledAt     *int64   `json:"sampled_at"`
	MsgRate       *float64 `json:"msg_rate"`
	EventRate     *float64 `json:"event_rate"`
	MsgRateNow    *float64 `json:"msg_rate_now"`
	EventRateNow  *float64 `json:"event_rate_now"`
	Degraded      bool     `json:"degraded"`
}

func degraded() Stats { return Stats{MessagesTotal: "0", EventsTotal: "0", Degraded: true} }

type rates struct{ msg, event *float64 }

type sample struct{ messages, events, at int64 }

type window struct {
	spanMs  int64
	samples []sample
	rates   rates
}

func (w *window) regressed(next sample) bool {
	n := len(w.samples)
	if n == 0 {
		return false
	}
	last := w.samples[n-1]
	return next.messages < last.messages || next.events < last.events
}

func (w *window) add(next sample) rates {
	if w.regressed(next) {
		w.samples = w.samples[:0]
	}
	w.samples = append(w.samples, next)
	for len(w.samples) > 1 && next.at-w.samples[1].at >= w.spanMs {
		w.samples = w.samples[1:]
	}
	first := w.samples[0]
	span := next.at - first.at
	if span < minSpanMs {
		return w.rates
	}
	seconds := float64(span) / 1000
	msg, event := float64(next.messages-first.messages)/seconds, float64(next.events-first.events)/seconds
	w.rates = rates{msg: &msg, event: &event}
	return w.rates
}

type Totals func(ctx context.Context, userID string, names []string) map[string]string

type counts struct {
	messagesText, eventsText string
	messages, events         int64
}

type Sampler struct {
	totals Totals
	now    func() time.Time

	mu      sync.Mutex
	latest  *Stats
	nowWin  window
	avgWin  window
	started sync.Once
}

func NewSampler(totals Totals, now func() time.Time) *Sampler {
	if now == nil {
		now = time.Now
	}
	return &Sampler{totals: totals, now: now, nowWin: window{spanMs: rateNow.Milliseconds()}, avgWin: window{spanMs: rateAvg.Milliseconds()}}
}

func (s *Sampler) read(ctx context.Context) (counts, bool) {
	totals := s.totals(ctx, botScopeUser, []string{counterMessage, counterEvent})
	if totals == nil {
		return counts{}, false
	}
	messages, errMessages := strconv.ParseInt(totals[counterMessage], 10, 64)
	events, errEvents := strconv.ParseInt(totals[counterEvent], 10, 64)
	if errMessages != nil || errEvents != nil {
		return counts{}, false
	}
	return counts{messagesText: totals[counterMessage], eventsText: totals[counterEvent], messages: messages, events: events}, true
}

func (s *Sampler) record(read counts) Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := s.now().UnixMilli()
	next := sample{messages: read.messages, events: read.events, at: at}
	now, avg := s.nowWin.add(next), s.avgWin.add(next)
	return Stats{
		MessagesTotal: read.messagesText, EventsTotal: read.eventsText, SampledAt: &at,
		MsgRate: avg.msg, EventRate: avg.event, MsgRateNow: now.msg, EventRateNow: now.event,
	}
}

func (s *Sampler) load(ctx context.Context) Stats {
	read, ok := s.read(ctx)
	if !ok {
		return degraded()
	}
	return s.record(read)
}

func (s *Sampler) store(stats Stats) {
	s.mu.Lock()
	s.latest = &stats
	s.mu.Unlock()
}

func (s *Sampler) Sample(ctx context.Context) { s.store(s.load(ctx)) }

func (s *Sampler) cached() (Stats, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.latest == nil {
		return Stats{}, false
	}
	return *s.latest, true
}

func (s *Sampler) Stats(ctx context.Context) Stats {
	s.started.Do(func() { go s.run() })
	if latest, ok := s.cached(); ok {
		return latest
	}
	s.Sample(ctx)
	latest, _ := s.cached()
	return latest
}

func (s *Sampler) run() {
	for range time.Tick(sampleEvery) {
		s.Sample(context.Background())
	}
}

type Source interface {
	PublicLiveBoard(ctx context.Context, name string, limit int64) ([]services.PublicRanked, bool)
	PublicFeedBoard(ctx context.Context, limit int) (modulesrpc.FeedBoardReply, error)
	AccountState(ctx context.Context, userID string) (services.AccountState, error)
}
