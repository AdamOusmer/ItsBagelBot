// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"strconv"

	"ItsBagelBot/internal/domain/overlays"
	"ItsBagelBot/internal/domain/overlays/feed"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	"ItsBagelBot/pkg/songqueue/songwatch"
)

type songPages struct {
	overlayPages[feed.SongFrame]
	watch *songwatch.Watch
}

func newSongPages() *songPages {
	p := &songPages{}
	p.template = overlays.TemplateSongs
	p.queue = "gossip-songs"
	p.onPresence = p.track
	return p
}

func (p *songPages) ShowSongs(ctx context.Context, channel uint64, frame feed.SongFrame) error {
	return p.publish(ctx, strconv.FormatUint(channel, 10), frame)
}

func (p *songPages) track(ctx context.Context, channel uint64, notice overlaysrpc.Presence) error {
	if notice.State == overlaysrpc.PresenceClosed {
		return p.watch.Close(ctx, channel, notice.Session)
	}
	return p.watch.Open(ctx, channel, notice.Session)
}
