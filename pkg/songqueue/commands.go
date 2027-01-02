// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/valkey"
)

func (o *SpotifyQueueObserver) Handle(ctx context.Context, c Command) Result {
	if c.Action == actionProbe {
		return o.probe(ctx)
	}
	if c.Channel == 0 {
		return Result{Error: "invalid channel"}
	}
	var r Result
	if c.Action == actionResolve {
		return o.resolveAdmission(ctx, c)
	}
	err := o.execute(ctx, c, &r)
	if err == nil {
		return r
	}
	if code := refusalCode(err); code != "" {
		r.Failure = code
		return r
	}
	r.Error = "song queue unavailable"
	return r
}

func (o *SpotifyQueueObserver) probe(ctx context.Context) Result {
	if o.Policy == nil {
		return Result{}
	}
	reply, err := o.Policy(ctx, 0, false)
	return Result{Found: err == nil && reply.Ready}
}

func (o *SpotifyQueueObserver) execute(ctx context.Context, c Command, r *Result) error {
	var err error
	switch c.Action {
	case actionAdd:
		return o.admit(ctx, c, r)
	case actionRetract:
		r.Entry, r.Found, err = o.Songs.RetractOwn(ctx, c.Channel, c.Requester)
	case actionRemove:
		r.Entry, r.Found, err = o.Songs.RemoveAt(ctx, c.Channel, c.Number)
	case actionClear:
		return o.Songs.Clear(ctx, c.Channel)
	case actionSnapshot:
		snapshot, readErr := o.Songs.Snapshot(ctx, c.Channel, c.Number)
		r.Snapshot = snapshot.forChat()
		return readErr
	case actionWake:
		return o.Wake(ctx, c.Channel)
	default:
		return errors.New("invalid action")
	}
	r.Position = r.Entry.Position
	r.Entry = chatSong(r.Entry)
	return err
}

func (o *SpotifyQueueObserver) Wake(ctx context.Context, id uint64) error {
	due := valkey.DueIndex{Key: valkey.SongWatchDue}
	return due.LapseNow(ctx, o.Valkey, valkey.DueNotice{Member: strconv.FormatUint(id, 10), Channel: valkey.SongWatchWake})
}

func (s *ValkeySongQueueStore) Unqueue(ctx context.Context, req gossiprpc.SpotifyUnqueueRequest) gossiprpc.SpotifyUnqueueReply {
	id, valid := gossiprpc.ParseSongChannel(req.ChannelID)
	if !valid || !req.ValidSelection() {
		return gossiprpc.SpotifyUnqueueReply{Error: "invalid selection"}
	}
	release, err := s.claimWriter(ctx, id)
	if err != nil {
		return gossiprpc.SpotifyUnqueueReply{Error: "song queue unavailable"}
	}
	defer release()
	removed, err := valkey.RemoveSongRequests(ctx, s.client, req.ChannelID, valkey.SongQueueSelection{IDs: req.IDs})
	if errors.Is(err, valkey.ErrSongPlaybackChanged) {
		return gossiprpc.SpotifyUnqueueReply{}
	}
	if err != nil {
		return gossiprpc.SpotifyUnqueueReply{Error: "song queue unavailable"}
	}
	return gossiprpc.SpotifyUnqueueReply{Removed: removed}
}

func chatSong(e SongEntry) SongEntry {
	return SongEntry{
		RequestID: e.RequestID, TrackID: e.TrackID, Title: e.Title,
		Artists: slices.Clone(e.Artists), DurationMS: e.DurationMS, ArtworkURL: e.ArtworkURL,
		URL: e.URL, RequesterID: e.RequesterID, RequesterName: e.RequesterName,
	}
}

func (s SongQueueSnapshot) forChat() SongQueueSnapshot {
	var snapshot SongQueueSnapshot
	if s.Current != nil {
		current := chatSong(*s.Current)
		snapshot.Current = &current
	}
	if len(s.UpNext) > 0 {
		snapshot.UpNext = make([]SongEntry, 0, len(s.UpNext))
	}
	for _, e := range s.UpNext {
		snapshot.UpNext = append(snapshot.UpNext, chatSong(e))
	}
	return snapshot
}

func (c Command) requestedSong() SongEntry {
	e := c.Entry
	song := chatSong(e)
	song.OnlineOnly = e.OnlineOnly
	if e.Reward != nil {
		song.Reward = &SongReward{RewardID: e.Reward.RewardID, RedemptionID: e.Reward.RedemptionID}
	}
	return song
}

func (o *SpotifyQueueObserver) admit(ctx context.Context, c Command, r *Result) error {
	if c.Entry.TrackID == "" || c.Entry.RequestID == "" {
		return errors.New("invalid request")
	}
	reply, err := o.shared(ctx, gossiprpc.Request{ChannelID: strconv.FormatUint(c.Channel, 10)})
	if err != nil {
		return err
	}
	if reply.Error != "" {
		r.Failure = reply.Error
		return nil
	}
	if reply.Unchanged || reply.RetryAfterMS > 0 {
		r.Failure = gossiprpc.RefusalSpotifyBusyShortly
		return nil
	}
	if reply.Current == nil {
		r.Failure = gossiprpc.RefusalSpotifyNoDevice
		return nil
	}
	r.Position, err = o.Songs.Add(ctx, c.Channel, c.requestedSong(), c.Limits)
	return err
}

func (o *SpotifyQueueObserver) Refresh(ctx context.Context, req gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error) {
	if req.Progress {
		return o.shared(ctx, req)
	}
	return o.refresh(ctx, req)
}

func (o *SpotifyQueueObserver) shared(ctx context.Context, req gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error) {
	if o.Share != nil {
		return o.Share(ctx, req, o.refresh)
	}
	return o.refresh(ctx, req)
}

func (o *SpotifyQueueObserver) refresh(ctx context.Context, req gossiprpc.Request) (gossiprpc.SpotifyQueueReply, error) {
	id, valid := gossiprpc.ParseSongChannel(req.ChannelID)
	if !valid {
		return gossiprpc.SpotifyQueueReply{}, errors.New("invalid channel")
	}
	at := time.Now().UnixNano()
	reply, err := o.Gossip.ReadQueue(ctx, req)
	if err != nil || reply.Error != "" {
		return reply, err
	}
	if reply.Unchanged || reply.RetryAfterMS > 0 {
		return reply, nil
	}
	ids := PlayerQueueIDsOf(reply)
	ids.ObservedAt = at
	_, err = o.Songs.SyncQueue(ctx, id, ids, 0)
	return reply, err
}

func (o *SpotifyQueueObserver) resolveAdmission(ctx context.Context, c Command) Result {
	snapshot, err := o.Songs.Snapshot(ctx, c.Channel, -1)
	if err != nil {
		return Result{Error: "admission unavailable"}
	}
	return Result{Position: snapshot.requestPosition(c.Entry.RequestID)}
}
