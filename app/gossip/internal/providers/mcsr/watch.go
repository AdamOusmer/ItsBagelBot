// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/valkey"

	valkeygo "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

type Ranked struct {
	provider.Provider
	api *api
}

type Watch struct {
	*api
	client valkeygo.Client
	due    valkey.WatchedDue
	send   func(context.Context, string, feed.RankedFrame) error
}

func (p *Ranked) BindWatch(client valkeygo.Client, send func(context.Context, string, feed.RankedFrame) error) *Watch {
	p.api.watch = &Watch{api: p.api, client: valkey.Primary(client), send: send, due: valkey.WatchedDue{
		DueIndex: valkey.DueIndex{Key: gossiprpc.RankedWatchDue}, Interval: time.Minute + time.Second, Spacing: 100 * time.Millisecond,
	}}
	return p.api.watch
}

func (w *Watch) Presence(ctx context.Context, channel uint64, notice overlaysrpc.Presence) error {
	id := strconv.FormatUint(channel, 10)
	page := valkey.PageLease{Channel: id, Session: notice.Session, Heartbeat: notice.State == overlaysrpc.PresenceAlive}
	switch notice.State {
	case overlaysrpc.PresenceOpen, overlaysrpc.PresenceAlive:
		page.Lifetime = 90 * time.Second
	case overlaysrpc.PresenceClosed:
		_, err := w.due.Track(ctx, w.client, page)
		return err
	default:
		return nil
	}
	state, err := w.due.Track(ctx, w.client, page)
	if err != nil || state == "" {
		return err
	}
	if notice.State == overlaysrpc.PresenceOpen {
		if err := w.promote(ctx, id); err != nil {
			return err
		}
	}
	return w.replay(ctx, id, state, page.Heartbeat)
}

func (w *Watch) replay(ctx context.Context, id, state string, heartbeat bool) error {
	if heartbeat {
		won, err := w.cache.Claim(ctx, core.Key(providerName, "replay", id), 25*time.Second)
		if err != nil || !won {
			return err
		}
	}
	if state == "live" {
		return w.replayLive(ctx, id)
	}
	var frame feed.RankedFrame
	_, err := w.cache.GetJSON(ctx, gossiprpc.RankedFrameKey(state), &frame)
	if err != nil {
		return err
	}
	return w.send(ctx, id, frame)
}

func (w *Watch) replayLive(ctx context.Context, id string) error {
	var snap snapshot
	if _, err := w.cache.GetJSON(ctx, snapshotKey(id), &snap); err != nil {
		return err
	}
	if snap.Stream == "" {
		return w.send(ctx, id, feed.RankedFrame{})
	}
	frame, err := w.last(ctx, snap)
	if err != nil {
		return err
	}
	return w.send(ctx, id, frame)
}

func (w *Watch) session(ctx context.Context, id string, frame feed.RankedFrame) error {
	if w == nil {
		return nil
	}
	entry := valkey.DueEntry{Member: id}
	if frame.Active {
		entry.After = snapshotTTL
	}
	if err := w.due.Stream(ctx, w.client, entry); err != nil {
		return err
	}
	if err := w.send(ctx, id, frame); err != nil {
		w.log.Warn("ranked session frame unavailable", zap.String("channel", id), zap.Error(err))
	}
	return nil
}

func (w *Watch) last(ctx context.Context, snap snapshot) (feed.RankedFrame, error) {
	var frame feed.RankedFrame
	ok, err := w.cache.GetJSON(ctx, gossiprpc.RankedFrameKey(snap.Stream), &frame)
	if !ok {
		frame = feed.RankedFrame{Active: true, Elo: snap.Elo}
	}
	return frame, err
}

const holdKey = "gossip:mcsr:overlay:hold"

func (w *Watch) poll(ctx context.Context, id string) error {
	t, err := w.target(ctx, id)
	if err != nil || t.account == "" {
		return err
	}
	p, err := w.current(ctx, id, t)
	if err != nil {
		w.backoff(ctx, err)
		return err
	}
	return w.render(ctx, id, t, p)
}

func (w *Watch) current(ctx context.Context, id string, t target) (player, error) {
	if p, ok := w.tracked(ctx, t.account); ok {
		return p, w.follow(ctx, p.id(), id)
	}
	premium, err := w.premium(ctx, id)
	if err != nil {
		return player{}, err
	}
	req := gossiprpc.Request{Account: t.account, ChannelID: id, IsPremium: premium}
	return w.sync(ctx, syncRequest{Request: req, since: t.snap, admit: w.overlayAdmission(req)})
}

func (w *Watch) promote(ctx context.Context, id string) error {
	premium, err := w.premium(ctx, id)
	if err != nil || !premium {
		return err
	}
	return w.due.Wake(ctx, w.client, valkey.WatchedWake{Member: id, First: true})
}

func (w *Watch) wake(ctx context.Context, id string) error {
	premium, err := w.premium(ctx, id)
	if err != nil {
		return err
	}
	return w.due.Wake(ctx, w.client, valkey.WatchedWake{Member: id, First: premium})
}

func (w *Watch) premium(ctx context.Context, id string) (bool, error) {
	channel, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return false, err
	}
	status, active, _, _, _, err := projection.NewStore(w.client).GetUser(ctx, channel)
	return projection.User{Status: status, IsActive: active}.Premium(), err
}

func (w *Watch) target(ctx context.Context, id string) (target, error) {
	var snap snapshot
	if _, err := w.cache.GetJSON(ctx, snapshotKey(id), &snap); err != nil {
		return target{}, err
	}
	if snap.Stream != "" {
		return target{account: snap.Account, stream: snap.Stream, snap: snap}, nil
	}
	state, err := w.due.Current(ctx, w.client, id)
	if err != nil || !strings.HasPrefix(state, "preview:") {
		return target{}, err
	}
	account, err := w.previewAccount(ctx, id)
	return target{account: strings.ToLower(account), stream: state}, err
}

func (w *Watch) previewAccount(ctx context.Context, id string) (string, error) {
	channel, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return "", err
	}
	mod, ok, err := projection.NewStore(w.client).GetModule(ctx, channel, providerName)
	if err != nil || !ok {
		return "", err
	}
	if !mod.IsEnabled || len(mod.Configs) == 0 {
		return "", nil
	}
	var cfg struct {
		Account string `json:"account"`
		UUID    string `json:"accountUuid"`
	}
	if err := codec.Unmarshal(mod.Configs, &cfg); err != nil {
		return "", err
	}
	return cmp.Or(strings.TrimSpace(cfg.UUID), strings.TrimSpace(cfg.Account)), nil
}

func (w *Watch) render(ctx context.Context, id string, t target, p player) error {
	var previous feed.RankedFrame
	if _, err := w.cache.GetJSON(ctx, gossiprpc.RankedFrameKey(t.stream), &previous); err != nil {
		return err
	}
	now, err := w.target(ctx, id)
	if err != nil || now.stream != t.stream {
		return err
	}
	frame := t.frame(p, previous.Best)
	if err := w.cache.SetJSON(ctx, gossiprpc.RankedFrameKey(t.stream), frame, snapshotTTL); err != nil {
		return err
	}
	return w.send(ctx, id, frame)
}

func (w *Watch) backoff(ctx context.Context, err error) {
	var upstream *core.UpstreamError
	if !errors.As(err, &upstream) || upstream.Status != http.StatusTooManyRequests {
		return
	}
	if upstream.LocalDeny {
		return
	}
	if e := w.cache.SetJSON(ctx, holdKey, true, max(upstream.RetryAfter, time.Minute)); e != nil {
		w.log.Warn("ranked cooldown failed", zap.Error(e))
	}
}

func (w *Watch) held(ctx context.Context) (bool, error) {
	var hold bool
	return w.cache.GetJSON(ctx, holdKey, &hold)
}

func (w *Watch) Run(ctx context.Context) {
	var loops sync.WaitGroup
	loops.Go(func() { w.loop(ctx, w.feedStep) })
	loops.Go(func() { w.loop(ctx, w.step) })
	loops.Wait()
}

func (w *Watch) loop(ctx context.Context, step func(context.Context) (time.Duration, error)) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			wait, err := step(ctx)
			if err != nil && ctx.Err() == nil {
				w.log.Warn("ranked observation failed", core.ErrorFields(err)...)
			}
			timer.Reset(wait)
		}
	}
}

func (w *Watch) step(ctx context.Context) (time.Duration, error) {
	work, cancel := context.WithTimeout(ctx, 2*httpTimeout+time.Second)
	defer cancel()
	if held, err := w.held(work); held || err != nil {
		return time.Second, err
	}
	id, wait, err := w.due.Take(work, w.client)
	if err != nil || id == "" {
		return wait, err
	}
	start := time.Now()
	err = w.poll(work, id)
	return max(0, wait-time.Since(start)), err
}
