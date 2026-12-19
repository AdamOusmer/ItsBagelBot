// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"time"

	"ItsBagelBot/app/gossip/internal/provider"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/songqueue"
	"ItsBagelBot/pkg/songqueue/songwatch"
	"ItsBagelBot/pkg/valkey"

	"github.com/nats-io/nats.go"
)

type songChannels struct{ nc *nats.Conn }

func (s songChannels) request(ctx context.Context, r songqueue.ChannelRequest) (songqueue.ChannelReply, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var out songqueue.ChannelReply
	err := bus.RequestInto(ctx, s.nc, bus.RPCRequest{Subject: songqueue.ChannelSubject, Body: r}, &out)
	return out, err
}

func (s songChannels) policy(ctx context.Context, id uint64, live bool) (songqueue.ChannelReply, error) {
	return s.request(ctx, songqueue.ChannelRequest{Channel: id, Live: live, Probe: id == 0})
}

func (s songChannels) resolve(ctx context.Context, id uint64, payment valkey.SongSettlement) error {
	_, err := s.request(ctx, songqueue.ChannelRequest{Channel: id, Payment: &payment})
	return err
}

func (w jobsWiring) prepareSongs(d *provider.Deps) *songPages {
	if d.SpotifyKeys == nil {
		return nil
	}
	log := w.log.Named("songwatch")
	pages := &songPages{log: log}
	channels := songChannels{w.rpc}
	store := songqueue.NewValkeySongQueueStore(w.store, 48*time.Hour, log)
	store.MigrateLegacy = !w.cfg.SongQueueBridge
	d.Songs = &songqueue.SpotifyQueueObserver{Policy: channels.policy, Resolve: channels.resolve, Songs: store, Pages: pages, Valkey: valkey.Primary(w.store), Now: time.Now}
	pages.watch = songwatch.New(w.store, d.Songs.Observe, log)
	pages.watch.MigrateLegacy = store.MigrateLegacy
	return pages
}

func (w jobsWiring) startSongs(wiring bus.RPCWiring, pages *songPages) error {
	if pages == nil {
		return nil
	}
	if err := bus.Serve(wiring.Within(10*time.Second), w.cfg.SubjectPrefix+"."+gossiprpc.SpotifyRequests, w.deps.Songs.Handle); err != nil {
		return err
	}
	if err := bus.Serve(wiring, w.cfg.SubjectPrefix+"."+gossiprpc.SpotifyUnqueue, w.deps.Songs.Songs.Unqueue); err != nil {
		return err
	}
	go pages.watch.Run(w.ctx)
	go w.connectSongPages(pages)
	return nil
}
