// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"slices"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"go.uber.org/zap"
)

const tracedUpNext = 5

func (o *SpotifyQueueObserver) traceSent(channel uint64, sample playbackSample) {
	if o.Log == nil || sample.queue.Sent == 0 {
		return
	}
	song, reply := sample.queue.UpNext[0], sample.reply
	upcoming := make([]string, 0, tracedUpNext)
	for _, track := range reply.UpNext[:min(len(reply.UpNext), tracedUpNext)] {
		upcoming = append(upcoming, track.ID+" "+track.Name)
	}
	var current gossiprpc.SpotifyTrack
	if reply.Current != nil {
		current = *reply.Current
	}
	var source gossiprpc.SpotifyPlayerSource
	if reply.Source != nil {
		source = *reply.Source
	}
	o.Log.Info("sent song check",
		zap.Uint64("channel", channel),
		zap.String("song", song.TrackID),
		zap.String("song_title", song.Title),
		zap.Int("songs_ahead", slices.IndexFunc(reply.UpNext, func(t gossiprpc.SpotifyTrack) bool { return t.ID == song.TrackID })),
		zap.String("playing", current.ID),
		zap.String("playing_title", current.Name),
		zap.Bool("is_playing", reply.Playing),
		zap.Int64("progress_ms", reply.ProgressMS),
		zap.Int64("duration_ms", reply.DurationMS),
		zap.String("device", source.Device),
		zap.String("context", source.Context),
		zap.Bool("shuffle", source.Shuffle),
		zap.Int("listed", len(reply.UpNext)),
		zap.Strings("up_next", upcoming),
	)
}
