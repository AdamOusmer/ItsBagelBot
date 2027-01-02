// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"errors"
	"strconv"
	"time"

	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"

	"ItsBagelBot/pkg/songqueue/songwatch"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	valkey_go "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

const (
	songFramePrefix = "songwatch:frame:"
	songFrameTTL    = time.Hour
	songFrameUpNext = 5

	songEndPrefix  = "songwatch:end:"
	sentCheckEvery = 10 * time.Second
)

type Playback interface {
	ReadQueue(context.Context, gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error)
	Submit(context.Context, gossiprpc.Request) (gossiprpc.SpotifyPlayerReply, error)
}

func PlayerQueueIDsOf(reply gossiprpc.SpotifyQueueReply) PlayerQueueIDs {
	ids := PlayerQueueIDs{ProgressMS: reply.ProgressMS, Timed: reply.DurationMS > 0, UpcomingIDs: make([]string, 0, len(reply.UpNext))}
	for _, entry := range reply.UpNext {
		if entry.ID != "" {
			ids.UpcomingIDs = append(ids.UpcomingIDs, entry.ID)
			ids.Songs = append(ids.Songs, songName(entry.Name, entry.Artists))
		}
	}
	if reply.Current != nil {
		ids.CurrentID = reply.Current.ID
		ids.Songs = append(ids.Songs, songName(reply.Current.Name, reply.Current.Artists))
	}
	return ids
}

type SongPages interface {
	ShowSongs(ctx context.Context, channel uint64, frame feed.SongFrame) error
}

type playbackQueue interface {
	Unqueue(context.Context, gossiprpc.SpotifyUnqueueRequest) gossiprpc.SpotifyUnqueueReply
	Requests
	SyncPlaying(context.Context, uint64, string) (bool, error)
	SyncQueue(context.Context, uint64, PlayerQueueIDs, int) (SongQueueSnapshot, error)
	claimSong(context.Context, uint64, SongEntry) (bool, error)
	finishSong(context.Context, uint64, SongEntry, handoffOutcome) error
	ackSong(context.Context, uint64, string) error
	expireSongs(context.Context, uint64, bool, bool) error
}

type QueueRefresh func(context.Context, gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error)

type SpotifyQueueObserver struct {
	Policy  func(context.Context, uint64, bool) (ChannelReply, error)
	Resolve func(context.Context, uint64, pkg_valkey.SongSettlement) error

	Share  func(context.Context, gossiprpc.Request, QueueRefresh) (gossiprpc.SpotifyQueueReply, error)
	Gossip Playback
	Songs  playbackQueue
	Pages  SongPages
	Valkey valkey_go.Client
	Now    func() time.Time
	Log    *zap.Logger
}

type playbackSample struct {
	observedAt int64
	overlay    bool
	endsAt     int64
	last       feed.SongFrame
	reply      gossiprpc.SpotifyQueueReply
	queue      SongQueueSnapshot
}

func (o *SpotifyQueueObserver) Observe(ctx context.Context, channel uint64, overlay bool) (songwatch.Observation, error) {
	sample := playbackSample{overlay: overlay}
	active, err := o.prepare(ctx, channel, &sample)
	if err != nil || !active {
		return songwatch.Observation{Drained: !active}, err
	}
	sample.observedAt = time.Now().UnixNano()
	if sample.steady() {
		sample.endsAt, _ = pkg_valkey.GetJSON[int64](ctx, pkg_valkey.NewKV(o.Valkey), songEndKey(channel))
	}
	sample.reply, err = o.read(ctx, channel, sample)
	obs := sample.timing()
	if err != nil || obs.Hold > 0 {
		return obs, err
	}
	err = o.applyPlayback(ctx, channel, sample, &obs)
	if traceErr := o.traceSent(ctx, channel, sample); traceErr != nil {
		o.Log.Warn("song trace write failed", zap.Error(traceErr))
	}
	return obs, err
}

func (s playbackSample) steady() bool {
	return !s.overlay && s.queue.Sent > 0 && !needsConfirmation(s.queue.UpNext[0])
}

func (s playbackSample) pendingTrack() string {
	if s.endsAt == 0 {
		return ""
	}
	return s.queue.UpNext[0].TrackID
}

func (s playbackSample) untimed() bool {
	return s.endsAt > 0 && s.reply.DurationMS == 0 && s.reply.StillNext(s.pendingTrack())
}

func (s playbackSample) timing() songwatch.Observation {
	obs := songwatch.Observation{Remaining: trackRemaining(s.reply), Hold: time.Duration(s.reply.RetryAfterMS) * time.Millisecond}
	if s.untimed() {
		obs.Remaining = max(0, time.Until(time.UnixMilli(s.endsAt)))
	}
	return obs
}

func (o *SpotifyQueueObserver) rememberEnd(ctx context.Context, channel uint64, sample playbackSample) error {
	left := trackRemaining(sample.reply)
	if left <= sentCheckEvery || !sample.steady() {
		return nil
	}
	return pkg_valkey.SetJSON(ctx, pkg_valkey.NewKV(o.Valkey), pkg_valkey.Key{Name: songEndKey(channel), TTL: left}, time.Now().Add(left).UnixMilli())
}

func (s playbackSample) knownTrack() string {
	if s.queue.Sent > 0 {
		head := s.queue.UpNext[0]
		if head.SentAt > 0 || head.Repeat {
			return ""
		}
	}
	return s.last.PlayingID()
}

func (o *SpotifyQueueObserver) applyPlayback(ctx context.Context, channel uint64, sample playbackSample, obs *songwatch.Observation) error {
	if o.Songs != nil && !sample.reply.Unchanged {
		ids := PlayerQueueIDsOf(sample.reply)
		ids.ObservedAt = sample.observedAt
		depth := 1
		if sample.overlay {
			depth = songFrameUpNext
		}
		queue, err := o.Songs.SyncQueue(ctx, channel, ids, depth)
		if err != nil {
			return err
		}
		sample.queue = queue
	}
	obs.Drained = !sample.overlay && sample.queue.empty()
	sample.queue.scheduleCheck(obs)
	err := errors.Join(o.rememberEnd(ctx, channel, sample), o.plan(ctx, channel, sample, obs))
	if sample.overlay {
		return errors.Join(err, o.show(ctx, channel, o.frame(ctx, channel, sample)))
	}
	return err
}

func (o *SpotifyQueueObserver) prepare(ctx context.Context, channel uint64, sample *playbackSample) (bool, error) {
	if sample.overlay {
		sample.last, _ = pkg_valkey.GetJSON[feed.SongFrame](ctx, pkg_valkey.NewKV(o.Valkey), songFrameKey(channel))
	}
	if o.Songs == nil {
		return sample.overlay, nil
	}
	queue, err := o.pendingQueue(ctx, channel)
	sample.queue = queue
	return sample.overlay || !queue.empty(), err
}

func (o *SpotifyQueueObserver) pendingQueue(ctx context.Context, channel uint64) (SongQueueSnapshot, error) {
	queue, err := o.Songs.Snapshot(ctx, channel, 1)
	if err != nil {
		return SongQueueSnapshot{}, err
	}
	if err = o.settle(ctx, channel, queue); err != nil {
		return SongQueueSnapshot{}, err
	}
	if queue.expired() {
		queue, err = o.pruneQueue(ctx, channel, ChannelReply{Enabled: true, Live: true})
		if err != nil {
			return SongQueueSnapshot{}, err
		}
	}
	if queue.WaitingSince > 0 && o.Policy != nil {
		queue, err = o.activeRequests(ctx, channel, queue)
	}
	return queue, err
}

func (q SongQueueSnapshot) empty() bool {
	return q.Current == nil && len(q.UpNext) == 0
}

func songFrameKey(channel uint64) string { return songFramePrefix + strconv.FormatUint(channel, 10) }

func songEndKey(channel uint64) string { return songEndPrefix + strconv.FormatUint(channel, 10) }

func (o *SpotifyQueueObserver) read(ctx context.Context, channel uint64, sample playbackSample) (gossiprpc.SpotifyQueueReply, error) {
	req := gossiprpc.Request{ChannelID: strconv.FormatUint(channel, 10), Progress: true, TrackID: sample.knownTrack(), Pending: sample.pendingTrack()}
	reply, err := o.Gossip.ReadQueue(ctx, req)
	if err != nil {
		return reply, err
	}
	if reply.RetryAfterMS <= 0 && reply.Error != "" {
		err = errors.New(reply.Error)
	}
	return reply, err
}

func (o *SpotifyQueueObserver) frame(ctx context.Context, channel uint64, sample playbackSample) feed.SongFrame {
	reply, last := sample.reply, sample.last
	policy, err := o.Policy(ctx, channel, false)
	enabled := err == nil && policy.ChatRequests
	if reply.Unchanged {
		last.RequestsEnabled = enabled
		return o.progressed(last, reply)
	}
	frame := o.progressed(feed.SongFrame{RequestsEnabled: enabled}, reply)
	if reply.Current != nil {
		card := songCardOf(*reply.Current)
		if current := sample.queue.Current; current != nil && current.TrackID == card.ID {
			card.Requester = current.RequesterName
		}
		frame.Current = &card
	}
	frame.UpNext = sample.upcomingCards()
	return frame
}

func (sample playbackSample) upcomingCards() []feed.SongCard {
	cards := make([]feed.SongCard, 0, min(len(sample.reply.UpNext), songFrameUpNext))
	reply := sample.reply
	sent := sample.queue.UpNext[:sample.queue.Sent]
	for _, track := range reply.UpNext[:min(len(reply.UpNext), songFrameUpNext)] {
		card := songCardOf(track)
		if len(sent) > 0 && sent[0].TrackID == track.ID {
			card.Requester = sent[0].RequesterName
			sent = sent[1:]
		}
		cards = append(cards, card)
	}
	return cards
}

func (o *SpotifyQueueObserver) progressed(frame feed.SongFrame, reply gossiprpc.SpotifyQueueReply) feed.SongFrame {
	frame.ProgressMS = reply.ProgressMS
	frame.Playing = reply.Playing
	frame.At = o.Now().UnixMilli()
	return frame
}

func (o *SpotifyQueueObserver) show(ctx context.Context, channel uint64, frame feed.SongFrame) error {
	saved := pkg_valkey.SetJSON(ctx, pkg_valkey.NewKV(o.Valkey), pkg_valkey.Key{Name: songFrameKey(channel), TTL: songFrameTTL}, frame)
	return errors.Join(saved, o.Pages.ShowSongs(ctx, channel, frame))
}

func songCardOf(track gossiprpc.SpotifyTrack) feed.SongCard {
	return feed.SongCard{
		ID: track.ID, Title: track.Name, Artists: track.Artists, Image: track.ImageURL,
		DurationMS: track.DurationMS,
	}
}

func trackRemaining(reply gossiprpc.SpotifyQueueReply) time.Duration {
	if !reply.Playing || reply.DurationMS <= reply.ProgressMS {
		return 0
	}
	return time.Duration(reply.DurationMS-reply.ProgressMS) * time.Millisecond
}

func needsConfirmation(h SongEntry) bool { return h.Repeat || h.Unverified || h.MissingAt > 0 }

func (q SongQueueSnapshot) urgent() bool {
	return q.WaitingSince > 0 || needsConfirmation(q.UpNext[0])
}

func (q SongQueueSnapshot) scheduleCheck(obs *songwatch.Observation) {
	if q.Sent == 0 {
		return
	}
	next := sentCheckEvery
	settling := handoffLead - time.Since(time.UnixMilli(q.UpNext[0].SentAt))
	switch {
	case settling > 0:
		next = min(settling, 5*time.Second)
	case obs.Remaining <= 0 && !q.urgent():
		return
	}
	if obs.Remaining > 0 {
		next = min(next, obs.Remaining+time.Second)
	}
	obs.HandoffIn = next
}
