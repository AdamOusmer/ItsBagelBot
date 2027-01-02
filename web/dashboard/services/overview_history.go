// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/console/platform/swr"
)

const (
	recentStreams = 12
	summaryWindow = 30 * 24 * time.Hour
)

var streamHistoryPolicy = swr.Policy{Fresh: 10 * time.Second, SWR: 20 * time.Second, StaleIfError: 5 * time.Minute}

type StreamRecord struct {
	StartedAt   string `json:"startedAt"`
	EndedAt     string `json:"endedAt"`
	Messages    int64  `json:"messages"`
	Answered    int64  `json:"answered"`
	Redemptions int64  `json:"redemptions"`
	Points      int64  `json:"points"`
}

type StreamSummary struct {
	Streams     int   `json:"streams"`
	Minutes     int64 `json:"minutes"`
	Messages    int64 `json:"messages"`
	Answered    int64 `json:"answered"`
	Redemptions int64 `json:"redemptions"`
	Points      int64 `json:"points"`
}

type StreamHistory struct {
	CurrentStartedAt *string        `json:"currentStartedAt"`
	Recent           []StreamRecord `json:"recent"`
	Month            StreamSummary  `json:"month"`
	OK               bool           `json:"ok"`
}

func degradedStreamHistory() StreamHistory { return StreamHistory{Recent: []StreamRecord{}} }

func (s *Services) streamHistory(ctx context.Context, uid string) StreamHistory {
	list, err := fabric.ReadKey(ctx, s.Fabric, "stream-history:"+uid, streamHistoryPolicy, func(ctx context.Context) (loyaltyrpc.StreamList, error) {
		return callLoyalty[loyaltyrpc.StreamList](ctx, s, loyaltyrpc.VerbStreamList, rpc.Call{Body: loyaltyrpc.StreamListRequest{UserID: uid}})
	})
	if err != nil {
		return degradedStreamHistory()
	}
	return historyOf(list.Streams, time.Now())
}

func historyOf(streams []loyaltyrpc.StreamSession, now time.Time) StreamHistory {
	history := degradedStreamHistory()
	history.OK = true
	since := now.Add(-summaryWindow).UnixMilli()
	for _, stream := range streams {
		if stream.EndedAtMs == 0 {
			history.CurrentStartedAt = isoOrNil(time.UnixMilli(stream.StartedAtMs).UTC())
			continue
		}
		if len(history.Recent) < recentStreams {
			history.Recent = append(history.Recent, streamRecord(stream))
		}
		if stream.StartedAtMs >= since {
			history.Month.add(stream)
		}
	}
	return history
}

func streamRecord(stream loyaltyrpc.StreamSession) StreamRecord {
	return StreamRecord{
		StartedAt: time.UnixMilli(stream.StartedAtMs).UTC().Format(time.RFC3339Nano),
		EndedAt:   time.UnixMilli(stream.EndedAtMs).UTC().Format(time.RFC3339Nano),
		Messages:  stream.Messages, Answered: stream.Answered, Redemptions: stream.Redemptions, Points: stream.Points,
	}
}

func (m *StreamSummary) add(stream loyaltyrpc.StreamSession) {
	m.Streams++
	m.Minutes += (stream.EndedAtMs - stream.StartedAtMs) / time.Minute.Milliseconds()
	m.Messages += stream.Messages
	m.Answered += stream.Answered
	m.Redemptions += stream.Redemptions
	m.Points += stream.Points
}
