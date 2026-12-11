// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/songwatch"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	valkey_go "github.com/valkey-io/valkey-go"
)

const (
	songFramePrefix = "songwatch:frame:"
	songFrameTTL    = time.Hour
	songFrameUpNext = 5
	songRequestScan = 50
)

var spotifyPlayerQueue = GossipRoute{Provider: "spotify", Endpoint: "playerqueue"}

type SongWatcher interface {
	Wake(ctx context.Context, channel uint64) error
}

func PlayerQueueIDsOf(reply gossiprpc.SpotifyQueueReply) PlayerQueueIDs {
	ids := PlayerQueueIDs{UpcomingIDs: make([]string, 0, len(reply.UpNext))}
	for _, entry := range reply.UpNext {
		ids.UpcomingIDs = append(ids.UpcomingIDs, entry.ID)
	}
	if reply.Current != nil {
		ids.CurrentID = reply.Current.ID
	}
	return ids
}

type SongCard struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Artists    []string `json:"artists"`
	Image      string   `json:"image"`
	DurationMS int64    `json:"duration_ms"`
	Requester  string   `json:"requester"`
}

type SongFrame struct {
	Current    *SongCard  `json:"current"`
	UpNext     []SongCard `json:"up_next"`
	ProgressMS int64      `json:"progress_ms"`
	Playing    bool       `json:"playing"`
	At         int64      `json:"at"`
}

func (f SongFrame) playingID() string {
	if f.Current == nil {
		return ""
	}
	return f.Current.ID
}

type SongPages interface {
	ShowSongs(ctx context.Context, channel uint64, frame SongFrame) error
}

type SpotifyQueueObserver struct {
	Gossip GossipCaller
	Songs  SongQueueStore
	Pages  SongPages
	Valkey valkey_go.Client
	Now    func() time.Time
}

func (o *SpotifyQueueObserver) Observe(ctx context.Context, channel uint64) (songwatch.Observation, error) {
	last, _ := pkg_valkey.GetJSON[SongFrame](ctx, pkg_valkey.NewKV(o.Valkey), songFrameKey(channel))
	reply, err := o.read(ctx, channel, last.playingID())
	if err != nil {
		return songwatch.Observation{}, err
	}
	if reply.RetryAfterMS > 0 {
		return songwatch.Observation{Hold: time.Duration(reply.RetryAfterMS) * time.Millisecond}, nil
	}
	if reply.Error != "" {
		return songwatch.Observation{}, errors.New(reply.Error)
	}
	frame, err := o.frame(ctx, channel, reply, last)
	if err != nil {
		return songwatch.Observation{}, err
	}
	return songwatch.Observation{Remaining: trackRemaining(reply)}, o.show(ctx, channel, frame)
}

func songFrameKey(channel uint64) string { return songFramePrefix + strconv.FormatUint(channel, 10) }

func (o *SpotifyQueueObserver) read(ctx context.Context, channel uint64, known string) (gossiprpc.SpotifyQueueReply, error) {
	req := gossiprpc.Request{ChannelID: strconv.FormatUint(channel, 10), Progress: true, TrackID: known}
	var reply gossiprpc.SpotifyQueueReply
	err := o.Gossip.Call(ctx, spotifyPlayerQueue, req, &reply)
	return reply, err
}

func (o *SpotifyQueueObserver) frame(ctx context.Context, channel uint64, reply gossiprpc.SpotifyQueueReply, last SongFrame) (SongFrame, error) {
	if reply.Unchanged {
		return o.progressed(last, reply), nil
	}
	if _, err := o.Songs.SyncQueue(ctx, channel, PlayerQueueIDsOf(reply)); err != nil {
		return SongFrame{}, err
	}
	requests, err := o.Songs.Snapshot(ctx, channel, songRequestScan)
	if err != nil {
		return SongFrame{}, err
	}
	frame := o.progressed(SongFrame{UpNext: []SongCard{}}, reply)
	requesters := requestersOf(requests)
	if reply.Current != nil {
		card := songCardOf(*reply.Current, requesters)
		frame.Current = &card
	}
	for _, track := range reply.UpNext[:min(len(reply.UpNext), songFrameUpNext)] {
		frame.UpNext = append(frame.UpNext, songCardOf(track, requesters))
	}
	return frame, nil
}

func (o *SpotifyQueueObserver) progressed(frame SongFrame, reply gossiprpc.SpotifyQueueReply) SongFrame {
	frame.ProgressMS = reply.ProgressMS
	frame.Playing = reply.Playing
	frame.At = o.Now().UnixMilli()
	return frame
}

func (o *SpotifyQueueObserver) show(ctx context.Context, channel uint64, frame SongFrame) error {
	saved := pkg_valkey.SetJSON(ctx, pkg_valkey.NewKV(o.Valkey), pkg_valkey.Key{Name: songFrameKey(channel), TTL: songFrameTTL}, frame)
	return errors.Join(saved, o.Pages.ShowSongs(ctx, channel, frame))
}

func requestersOf(snapshot SongQueueSnapshot) map[string]string {
	names := make(map[string]string, len(snapshot.UpNext)+1)
	for _, entry := range snapshot.UpNext {
		names[entry.TrackID] = entry.RequesterName
	}
	if snapshot.Current != nil {
		names[snapshot.Current.TrackID] = snapshot.Current.RequesterName
	}
	return names
}

func songCardOf(track gossiprpc.SpotifyTrack, requesters map[string]string) SongCard {
	return SongCard{
		ID: track.ID, Title: track.Name, Artists: track.Artists, Image: track.ImageURL,
		DurationMS: track.DurationMS, Requester: requesters[track.ID],
	}
}

func trackRemaining(reply gossiprpc.SpotifyQueueReply) time.Duration {
	if !reply.Playing || reply.DurationMS <= reply.ProgressMS {
		return 0
	}
	return time.Duration(reply.DurationMS-reply.ProgressMS) * time.Millisecond
}
