// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"errors"
	"math/rand/v2"
	"strconv"
	"sync/atomic"
	"time"

	"ItsBagelBot/internal/domain/overlays"
	"ItsBagelBot/internal/domain/overlays/feed"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

var errOverlayDown = errors.New("overlay bus unavailable")

type overlayPages[T feed.FrameData] struct {
	conn       atomic.Pointer[nats.Conn]
	template   overlays.Template
	queue      string
	onPresence func(context.Context, uint64, overlaysrpc.Presence) error
}

func (p *overlayPages[T]) publish(ctx context.Context, id string, frame T) error {
	nc := p.conn.Load()
	if nc == nil || !nc.IsConnected() {
		return errOverlayDown
	}
	payload, err := codec.Marshal(feed.NewFrame(frame))
	if err != nil {
		return err
	}
	return bus.PublishCore(ctx, nc, overlaysrpc.StateSubject(id), payload)
}

func presenceChannel(subject string) (uint64, bool) {
	id, ok := overlaysrpc.PresenceUserID(subject)
	if !ok {
		return 0, false
	}
	channel, err := strconv.ParseUint(id, 10, 64)
	if err != nil || channel == 0 {
		return 0, false
	}
	return channel, strconv.FormatUint(channel, 10) == id
}

func (p *overlayPages[T]) presence(w jobsWiring, subject string, notice overlaysrpc.Presence) {
	if notice.Template != string(p.template) || notice.Session == "" {
		return
	}
	switch notice.State {
	case overlaysrpc.PresenceOpen, overlaysrpc.PresenceAlive, overlaysrpc.PresenceClosed:
	default:
		return
	}
	channel, valid := presenceChannel(subject)
	if !valid {
		return
	}
	ctx, cancel := context.WithTimeout(w.ctx, 5*time.Second)
	defer cancel()
	if err := p.onPresence(ctx, channel, notice); err != nil {
		w.log.Warn("overlay presence failed", zap.String("queue", p.queue), zap.Uint64("channel", channel), zap.Error(err))
	}
}

func (p *overlayPages[T]) connect(w jobsWiring) {
	for delay := jobsRetryBase; w.ctx.Err() == nil; delay = min(2*delay, jobsRetryMax/2) {
		err := p.run(w, bus.ConnectGossipJobs)
		if w.ctx.Err() != nil {
			return
		}
		wait := delay + rand.N(delay)
		w.log.Warn("overlay bus unavailable, retrying", zap.String("queue", p.queue), zap.Error(err), zap.Duration("retry_in", wait))
		select {
		case <-w.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (p *overlayPages[T]) run(w jobsWiring, connect func(string) (*nats.Conn, error)) error {
	nc, err := connect(w.hubURL)
	if err != nil {
		return err
	}
	defer nc.Close()
	closed := nc.StatusChanged(nats.CLOSED)
	defer nc.RemoveStatusListener(closed)
	if nc.IsClosed() {
		return errOverlayDown
	}
	p.conn.Store(nc)
	defer p.conn.Store(nil)
	presence, err := bus.QueueSubscribeCore(w.ctx, bus.CoreQueue{
		Connect: connect, URL: w.hubURL, Subject: overlaysrpc.PresenceSubjects, Queue: p.queue,
	}, func(subject string, notice overlaysrpc.Presence) { p.presence(w, subject, notice) })
	if err != nil {
		return err
	}
	defer presence.Close()
	select {
	case <-w.ctx.Done():
		return nil
	case <-closed:
	case <-presence.Done():
	}
	if w.ctx.Err() != nil {
		return nil
	}
	return errOverlayDown
}
