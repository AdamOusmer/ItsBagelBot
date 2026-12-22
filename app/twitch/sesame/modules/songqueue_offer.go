// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"strings"

	"ItsBagelBot/app/twitch/sesame/engine"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"go.uber.org/zap"
)

const songOfferAccept = "yes"

func (qc songQueueCmd) offerKey() engine.SongOfferKey {
	return engine.SongOfferKey{Channel: qc.c.BroadcasterID, Viewer: qc.c.Env.ChatterUserID}
}

func (qc songQueueCmd) acceptedOffer(ctx context.Context, query string) *gossiprpc.SpotifyTrack {
	if qc.deps.SongOffers == nil || !strings.EqualFold(strings.TrimSpace(query), songOfferAccept) {
		return nil
	}
	track, taken, err := qc.deps.SongOffers.Take(ctx, qc.offerKey())
	if err != nil {
		qc.log.Warn("songqueue: offer read failed", qc.c.BID(), zap.Error(err))
	}
	if !taken {
		return nil
	}
	qc.log.Info("songqueue: offered song accepted", qc.c.BID(), zap.String("track", track.ID))
	return &track
}

func (qc songQueueCmd) noMatch(ctx context.Context, query string, closest *gossiprpc.SpotifyTrack) string {
	offered := qc.offer(ctx, closest)
	qc.log.Info("songqueue: no song matched", qc.c.BID(), zap.String("query", query), zap.Bool("offered", offered))
	if !offered {
		return qc.render("", "songqueue.search.none")
	}
	return qc.render("", "songqueue.search.offer", "title", closest.Name, "artist", strings.Join(closest.Artists, ", "))
}

func (qc songQueueCmd) offer(ctx context.Context, closest *gossiprpc.SpotifyTrack) bool {
	if closest == nil || qc.deps.SongOffers == nil {
		return false
	}
	if qc.srRefusal() != "" || qc.trackRefusal(*closest) != "" {
		return false
	}
	if err := qc.deps.SongOffers.Offer(ctx, qc.offerKey(), *closest); err != nil {
		qc.log.Warn("songqueue: offer write failed", qc.c.BID(), zap.Error(err))
		return false
	}
	return true
}
