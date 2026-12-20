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
		DueIndex: valkey.DueIndex{Key: "mcsrwatch:due"}, Interval: time.Minute + time.Second, Spacing: p.api.spacing,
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
	return w.replay(ctx, id, state, page.Heartbeat)
}

func (w *Watch) replay(ctx context.Context, id, state string, heartbeat bool) error {
	if heartbeat {
		won, err := w.cache.Claim(ctx, core.Key(providerName, "replay", id), 25*time.Second)
		if err != nil || !won {
			return err
		}
	}
	if state != "live" {
		var frame feed.RankedFrame
		_, err := w.cache.GetJSON(ctx, core.Key(providerName, "frame", state), &frame)
		if err != nil {
			return err
		}
		return w.send(ctx, id, frame)
	}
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
	return w.send(ctx, id, frame.RankedFrame)
}

func (w *Watch) start(ctx context.Context, id string, elo int) error {
	if w == nil {
		return nil
	}
	if err := w.due.Stream(ctx, w.client, valkey.DueEntry{Member: id, After: snapshotTTL}); err != nil {
		return err
	}
	w.announce(ctx, id, feed.RankedFrame{Active: true, Elo: elo})
	return nil
}

func (w *Watch) stop(ctx context.Context, id string) error {
	if w == nil {
		return nil
	}
	if err := w.due.Stream(ctx, w.client, valkey.DueEntry{Member: id}); err != nil {
		return err
	}
	w.announce(ctx, id, feed.RankedFrame{})
	return nil
}

func (w *Watch) announce(ctx context.Context, id string, frame feed.RankedFrame) {
	if err := w.send(ctx, id, frame); err != nil {
		w.log.Warn("ranked session frame unavailable", zap.String("channel", id), zap.Error(err))
	}
}

func (w *Watch) last(ctx context.Context, snap snapshot) (observation, error) {
	var frame observation
	ok, err := w.cache.GetJSON(ctx, core.Key(providerName, "frame", snap.Stream), &frame)
	if !ok {
		frame.RankedFrame = feed.RankedFrame{Active: true, Elo: snap.Elo}
	}
	return frame, err
}

const holdKey = "gossip:mcsr:overlay:hold"

func (w *Watch) poll(ctx context.Context, id string) error {
	var snap snapshot
	_, err := w.cache.GetJSON(ctx, snapshotKey(id), &snap)
	if err != nil {
		return err
	}
	if snap.Stream == "" {
		return w.preview(ctx, id)
	}
	previous, err := w.last(ctx, snap)
	if err != nil {
		return err
	}
	next, fetchErr := w.observe(ctx, snap, previous)
	if fetchErr != nil {
		w.backoff(ctx, fetchErr)
		return fetchErr
	}
	return w.commit(ctx, id, snap, next)
}

func (w *Watch) preview(ctx context.Context, id string) error {
	state, err := w.due.Current(ctx, w.client, id)
	if err != nil || !strings.HasPrefix(state, "preview:") {
		return err
	}
	channel, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return err
	}
	mod, ok, err := projection.NewStore(w.client).GetModule(ctx, channel, providerName)
	if err != nil || !ok {
		return err
	}
	if !mod.IsEnabled || len(mod.Configs) == 0 {
		return nil
	}
	var cfg struct {
		Account string `json:"account"`
		UUID    string `json:"accountUuid"`
	}
	if err := codec.Unmarshal(mod.Configs, &cfg); err != nil {
		return err
	}
	account := cmp.Or(strings.TrimSpace(cfg.UUID), strings.TrimSpace(cfg.Account))
	if account == "" {
		return nil
	}
	return w.previewUser(ctx, id, state, strings.ToLower(account))
}

func (w *Watch) previewUser(ctx context.Context, id, state, account string) error {
	user, err := w.overlayUser(ctx, gossiprpc.Request{Account: account})
	if err != nil {
		w.backoff(ctx, err)
		return err
	}
	current, err := w.due.Current(ctx, w.client, id)
	if err != nil || current != state {
		return err
	}
	frame := feed.RankedFrame{Active: true, Elo: user.Elo}
	if err := w.cache.SetJSON(ctx, core.Key(providerName, "frame", state), frame, userTTL); err != nil {
		return err
	}
	return w.send(ctx, id, frame)
}

func (w *Watch) commit(ctx context.Context, id string, snap snapshot, frame observation) error {
	var live snapshot
	_, err := w.cache.GetJSON(ctx, snapshotKey(id), &live)
	if err != nil || live.Stream != snap.Stream {
		return err
	}
	if err := w.cache.SetJSON(ctx, core.Key(providerName, "frame", snap.Stream), frame, snapshotTTL); err != nil {
		return err
	}
	if frame.QuietSince > 0 && time.Since(time.Unix(frame.QuietSince, 0)) >= 15*time.Minute {
		if err := w.due.Postpone(ctx, w.client, valkey.DueEntry{Member: id, After: 5 * time.Minute}); err != nil {
			return err
		}
	}
	return w.send(ctx, id, frame.RankedFrame)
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

func (w *Watch) Run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			wait, err := w.step(ctx)
			if err != nil && ctx.Err() == nil {
				w.log.Warn("ranked observation failed", zap.Error(err))
			}
			timer.Reset(wait)
		}
	}
}

func (w *Watch) step(ctx context.Context) (time.Duration, error) {
	work, cancel := context.WithTimeout(ctx, 2*httpTimeout+time.Second)
	defer cancel()
	var hold bool
	if ok, err := w.cache.GetJSON(work, holdKey, &hold); ok || err != nil {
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
