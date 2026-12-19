// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"errors"
	"strconv"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/songqueue/songwatch"

	"github.com/nats-io/nats.go"
)

const handoffLead = 15 * time.Second
const withdrawalGrace = 10 * time.Second

func (s *ValkeySongQueueStore) claimSong(ctx context.Context, channel uint64, entry SongEntry) (bool, error) {
	claimed := false
	err := s.mutate(ctx, channel, nil, func(d *songQueueDoc) error {
		claimed = false
		if len(d.Up) > 0 || len(d.Waiting) == 0 {
			return nil
		}
		head := d.Waiting[0]
		if head.RequestID != entry.RequestID || head.TrackID != entry.TrackID {
			return nil
		}
		head.Repeat = entry.Repeat
		head.RepeatAfterMS = entry.RepeatAfterMS
		head.InFlight = true
		head.SentAt = time.Now().UnixMilli()
		head.Unverified = true
		d.Up = []SongEntry{head}
		d.Waiting = d.Waiting[1:]
		claimed = true
		return nil
	})
	return claimed, err
}

type handoffOutcome uint8

const (
	accepted handoffOutcome = iota
	uncertain
	retryLater
	rejected
)

func (s *ValkeySongQueueStore) finishSong(ctx context.Context, channel uint64, entry SongEntry, outcome handoffOutcome) error {
	return s.mutate(ctx, channel, nil, func(d *songQueueDoc) error {
		if len(d.Up) == 0 || d.Up[0].RequestID != entry.RequestID {
			return nil
		}
		h := &d.Up[0]
		if !h.InFlight {
			return nil
		}
		h.InFlight = false
		h.CompletedAt = time.Now().UnixNano()
		switch outcome {
		case accepted:
			h.Unverified = false
			d.Settle(h, true)
		case rejected, retryLater:
			finishRefusal(d, h, outcome)
		}
		return nil
	})
}

func finishRefusal(d *songQueueDoc, h *SongEntry, outcome handoffOutcome) {
	if outcome == rejected || h.CancelRetry {
		d.Settle(h, false)
	} else {
		h.Repeat = false
		h.RepeatAfterMS = 0
		h.SentAt = 0
		h.CompletedAt = 0
		h.Unverified = false
		h.SkipUntil = 0
		d.Waiting = append([]SongEntry{*h}, d.Waiting...)
	}
	d.Up = d.Up[1:]
}

func (o *SpotifyQueueObserver) plan(ctx context.Context, channel uint64, sample playbackSample, obs *songwatch.Observation) error {
	if !sample.queue.Ready || sample.reply.Current == nil {
		return nil
	}
	entry := sample.queue.UpNext[0]
	if !withinHandoff(entry, obs) {
		return nil
	}
	if err := o.validateHead(ctx, channel, entry); err != nil {
		return err
	}
	if sample.reply.Current.ID == entry.TrackID {
		entry.Repeat = true
		entry.RepeatAfterMS = sample.reply.ProgressMS
	}
	return o.dispatch(ctx, channel, entry, obs)
}

func (o *SpotifyQueueObserver) dispatch(ctx context.Context, channel uint64, entry SongEntry, obs *songwatch.Observation) error {
	claimed, err := o.Songs.claimSong(ctx, channel, entry)
	if err != nil || !claimed {
		obs.HandoffIn = time.Second
		return err
	}
	obs.HandoffIn = min(obs.Remaining+time.Second, 5*time.Second)
	outcome, err := o.submit(ctx, channel, entry, obs)
	if outcome == retryLater {
		obs.HandoffIn = 0
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	return errors.Join(err, o.Songs.finishSong(finish, channel, entry, outcome))
}

func (o *SpotifyQueueObserver) submit(ctx context.Context, channel uint64, entry SongEntry, obs *songwatch.Observation) (handoffOutcome, error) {
	req := gossiprpc.Request{ChannelID: strconv.FormatUint(channel, 10), TrackID: entry.TrackID}
	reply, err := o.Gossip.Submit(ctx, req)
	obs.Hold = time.Duration(reply.RetryAfterMS) * time.Millisecond
	if err == nil && reply.Error == "" {
		return accepted, nil
	}
	return classifyHandoff(reply, err), errors.New("Spotify queue write failed")
}

func classifyHandoff(reply gossiprpc.SpotifyPlayerReply, err error) handoffOutcome {
	if errors.Is(err, nats.ErrNoResponders) {
		return retryLater
	}
	var refusal bus.RPCReplyError
	if errors.As(err, &refusal) {
		reply.Code = string(refusal.Code)
	}
	switch reply.Code {
	case gossiprpc.SpotifyCodeThrottled, gossiprpc.SpotifyCodeNoDevice, gossiprpc.SpotifyCodeNotSent:
		return retryLater
	case gossiprpc.SpotifyCodeWriteRefused, gossiprpc.SpotifyCodePremium, gossiprpc.SpotifyCodeScope, gossiprpc.SpotifyCodeReauth:
		return rejected
	}
	return uncertain
}

func withinHandoff(entry SongEntry, obs *songwatch.Observation) bool {
	if entry.SkipUntil > time.Now().UnixMilli() {
		return true
	}
	if obs.Remaining > handoffLead {
		grace := time.Until(time.UnixMilli(entry.EnqueuedAt).Add(withdrawalGrace))
		obs.HandoffIn = min(obs.Remaining-handoffLead, grace)
		return obs.HandoffIn <= 0
	}
	return obs.Remaining > 0
}
