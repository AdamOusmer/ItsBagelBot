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

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/engine/songwatch"
	"ItsBagelBot/internal/domain/overlays"
	"ItsBagelBot/internal/domain/overlays/feed"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

const songPagesQueue = "sesame-songs"

var errSongPagesDown = errors.New("song overlay bus unavailable")

type songPages struct {
	conn  atomic.Pointer[nats.Conn]
	watch *songwatch.Watch
	log   *zap.Logger
}

func (p *songPages) ShowSongs(ctx context.Context, channel uint64, frame engine.SongFrame) error {
	nc := p.conn.Load()
	if nc == nil || !nc.IsConnected() {
		return errSongPagesDown
	}
	payload, err := codec.Marshal(overlaysrpc.StateFrame{Type: feed.FrameSongs, Data: frame})
	if err != nil {
		return err
	}
	return bus.PublishCore(ctx, nc, overlaysrpc.StateSubject(strconv.FormatUint(channel, 10)), payload)
}

func (p *songPages) presence(subject string, notice overlaysrpc.Presence) {
	if notice.Template != string(overlays.TemplateSongs) {
		return
	}
	id, _ := overlaysrpc.PresenceUserID(subject)
	channel, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.track(ctx, channel, notice); err != nil {
		p.log.Warn("song overlay presence not recorded", zap.Uint64("channel", channel), zap.Error(err))
	}
}

func (p *songPages) track(ctx context.Context, channel uint64, notice overlaysrpc.Presence) error {
	if notice.State == overlaysrpc.PresenceClosed {
		return p.watch.Close(ctx, channel, notice.Session)
	}
	return p.watch.Open(ctx, channel, notice.Session)
}

func (w wireCtx) connectSongPages(pages *songPages) {
	for delay := voiceRetryBase; w.ctx.Err() == nil; delay = min(2*delay, voiceRetryMax/2) {
		err := w.runSongPages(pages)
		if w.ctx.Err() != nil {
			return
		}
		wait := delay + rand.N(delay)
		w.log.Warn("song overlay bus unavailable, retrying", zap.Error(err), zap.Duration("retry_in", wait))
		select {
		case <-w.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (w wireCtx) runSongPages(pages *songPages) error {
	nc, err := bus.ConnectOverlays(w.cfg.NATSURL)
	if err != nil {
		return err
	}
	defer nc.Close()
	presence, err := bus.QueueSubscribeCore(w.ctx, bus.CoreQueue{
		Connect: bus.ConnectOverlays, URL: w.cfg.NATSURL, Subject: overlaysrpc.PresenceSubjects, Queue: songPagesQueue,
	}, pages.presence)
	if err != nil {
		return err
	}
	defer presence.Close()
	closed := nc.StatusChanged(nats.CLOSED)
	defer nc.RemoveStatusListener(closed)
	if nc.IsClosed() {
		return errSongPagesDown
	}
	pages.conn.Store(nc)
	defer pages.conn.Store(nil)
	select {
	case <-closed:
	case <-presence.Done():
	}
	if w.ctx.Err() != nil {
		return nil
	}
	return errSongPagesDown
}
