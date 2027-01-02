// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"go.uber.org/zap"
)

const (
	songBlockedOutcome  = "blocked"
	songNotFoundOutcome = "not_found"
)

type songRefusal struct {
	outcome string
	text    string
}

func (r songRefusal) refused() bool { return r.text != "" }

type songBlock struct {
	Kind string `json:"k"`
	ID   string `json:"id"`
}

type songBlocklist []songBlock

func (l songBlocklist) blocks(t gossiprpc.SpotifyTrack) bool {
	return slices.ContainsFunc(l, func(b songBlock) bool { return b.matches(t) })
}

func (b songBlock) matches(t gossiprpc.SpotifyTrack) bool {
	if b.ID == "" {
		return false
	}
	switch b.Kind {
	case "track":
		return b.ID == t.ID
	case "album":
		return b.ID == t.AlbumID
	case "artist":
		return slices.Contains(t.ArtistIDs, b.ID)
	}
	return false
}

type songViewer struct {
	ID string `json:"id"`
}

type songRules struct {
	MaxPerArtist     settingInt `json:"maxPerArtist"`
	MaxMinutes       settingInt `json:"maxMinutes"`
	RefuseExplicit   bool       `json:"refuseExplicit"`
	RefuseDuplicates bool       `json:"refuseDuplicates"`
}

func (r songRules) tooLong(t gossiprpc.SpotifyTrack) bool {
	length := time.Duration(t.DurationMS) * time.Millisecond
	return r.MaxMinutes > 0 && length.Minutes() > float64(r.MaxMinutes)
}

func (qc songQueueCmd) bannedRequester() bool {
	return slices.ContainsFunc(qc.cfg.BannedViewers, func(v songViewer) bool { return v.ID == qc.c.Env.ChatterUserID })
}

func (qc songQueueCmd) exemptFromLimits() bool {
	return qc.c.Chatter().Allows(module.RoleBroadcaster)
}

func (qc songQueueCmd) requestableTrack(ctx context.Context, query string) (*gossiprpc.SpotifyTrack, songRefusal) {
	track, failure := qc.resolveTrack(ctx, query)
	if failure != "" {
		qc.log.Info("songqueue: request refused", qc.c.BID(), zap.String("query", query), zap.String("outcome", songNotFoundOutcome))
		return nil, songRefusal{outcome: songNotFoundOutcome, text: failure}
	}
	if text := qc.trackRefusal(*track); text != "" {
		qc.logTrack("songqueue: request refused", *track, zap.String("query", query), zap.String("outcome", songBlockedOutcome))
		return nil, songRefusal{outcome: songBlockedOutcome, text: text}
	}
	return track, songRefusal{}
}

func (qc songQueueCmd) logTrack(what string, track gossiprpc.SpotifyTrack, fields ...zap.Field) {
	qc.log.Info(what, append(fields, qc.c.BID(), zap.String("track", track.ID), zap.String("title", track.Name),
		zap.String("artist", strings.Join(track.Artists, ", ")), zap.Bool("explicit", track.Explicit),
		zap.Int64("duration_ms", track.DurationMS))...)
}

func (qc songQueueCmd) trackRefusal(track gossiprpc.SpotifyTrack) string {
	rules := qc.cfg.Rules
	switch {
	case qc.cfg.Blocklist.blocks(track):
		return qc.render("", "songqueue.sr.blocked", "title", track.Name)
	case qc.exemptFromLimits():
		return ""
	case rules.RefuseExplicit && track.Explicit:
		return qc.render("", "songqueue.sr.explicit", "title", track.Name)
	case rules.tooLong(track):
		return qc.render("", "songqueue.sr.too_long", "title", track.Name, "limit", strconv.Itoa(int(rules.MaxMinutes)))
	}
	return ""
}

func (qc songQueueCmd) queueLimits() engine.SongQueueLimits {
	limits := engine.SongQueueLimits{MaxDepth: qc.maxDepth, PerRequester: qc.quotaFor()}
	if !qc.exemptFromLimits() {
		limits.PerArtist = int(qc.cfg.Rules.MaxPerArtist)
		limits.RefuseDuplicates = qc.cfg.Rules.RefuseDuplicates
	}
	return limits
}

func (qc songQueueCmd) queueRefusal(track gossiprpc.SpotifyTrack, err error) string {
	switch {
	case errors.Is(err, engine.ErrSongDuplicate):
		return qc.render("", "songqueue.add.duplicate", "title", track.Name)
	case errors.Is(err, engine.ErrSongArtistLimit):
		return qc.render("", "songqueue.add.artist",
			"artist", strings.Join(track.Artists, ", "),
			"limit", strconv.Itoa(int(qc.cfg.Rules.MaxPerArtist)),
		)
	}
	return ""
}
