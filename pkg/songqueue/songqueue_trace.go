// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"slices"
	"strconv"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"
)

const (
	tracePrefix  = "songwatch:trace:"
	traceTimeout = 500 * time.Millisecond
	traceUpNext  = 5
)

var traceLimit = pkg_valkey.ListCap{Keep: 1000, TTL: 24 * time.Hour}

type sentCheck struct {
	At         int64                          `json:"at"`
	TrackID    string                         `json:"tid"`
	Title      string                         `json:"title"`
	Ahead      int                            `json:"ahead"`
	Current    *gossiprpc.SpotifyTrack        `json:"current"`
	Playing    bool                           `json:"playing"`
	ProgressMS int64                          `json:"progress_ms"`
	DurationMS int64                          `json:"duration_ms"`
	Source     *gossiprpc.SpotifyPlayerSource `json:"source"`
	Untimed    bool                           `json:"untimed,omitempty"`
	Listed     int                            `json:"listed"`
	UpNext     []string                       `json:"up_next"`
}

func (s playbackSample) check() sentCheck {
	song, reply := s.queue.UpNext[0], s.reply
	out := sentCheck{
		At: s.observedAt / int64(time.Millisecond), TrackID: song.TrackID, Title: song.Title,
		Ahead:   slices.IndexFunc(reply.UpNext, func(t gossiprpc.SpotifyTrack) bool { return t.ID == song.TrackID }),
		Current: reply.Current, Playing: reply.Playing, ProgressMS: reply.ProgressMS, DurationMS: reply.DurationMS,
		Source: reply.Source, Untimed: s.untimed(), Listed: len(reply.UpNext),
	}
	for _, track := range reply.UpNext[:min(len(reply.UpNext), traceUpNext)] {
		out.UpNext = append(out.UpNext, track.ID+" "+track.Name)
	}
	return out
}

func (o *SpotifyQueueObserver) traceSent(ctx context.Context, channel uint64, sample playbackSample) error {
	if sample.queue.Sent == 0 {
		return nil
	}
	entry, err := codec.MarshalToString(sample.check())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, traceTimeout)
	defer cancel()
	key := tracePrefix + strconv.FormatUint(channel, 10)
	return pkg_valkey.PushCapped(ctx, o.Valkey, []pkg_valkey.ListPush{{Key: key, Element: entry}}, traceLimit)
}
