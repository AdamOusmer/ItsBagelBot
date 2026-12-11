// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package stats_test

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"

	"ItsBagelBot/web/dashboard/handlers/public/stats"
	"ItsBagelBot/web/dashboard/services"
)

func TestSamplerFillsRateWindows(t *testing.T) {
	reads := 0
	clock := time.Unix(1_700_000_000, 0)
	sampler := stats.NewSampler(func(context.Context, string, []string) map[string]string {
		reads++
		return map[string]string{"messages_processed": strconv.Itoa(100 * reads), "events_processed": strconv.Itoa(50 * reads)}
	}, func() time.Time { return clock })

	ctx := context.Background()
	sampler.Sample(ctx)
	first := sampler.Stats(ctx)
	requireAll(t, first, !first.Degraded, first.MessagesTotal == "100", first.SampledAt != nil, first.MsgRate == nil)
	clock = clock.Add(2 * time.Second)
	sampler.Sample(ctx)
	later := sampler.Stats(ctx)
	requireAll(t, later, valueOf(later.MsgRateNow) == 50, later.MsgRate != nil, valueOf(later.EventRate) == 25)
}

func valueOf(p *float64) float64 {
	if p == nil {
		return -1
	}
	return *p
}

func requireAll(t *testing.T, got any, checks ...bool) {
	t.Helper()
	if slices.Contains(checks, false) {
		t.Fatalf("got %+v", got)
	}
}

func TestSamplerDegradesWhenUnseeded(t *testing.T) {
	sampler := stats.NewSampler(func(context.Context, string, []string) map[string]string { return nil }, nil)
	got := sampler.Stats(context.Background())
	requireAll(t, got, got.Degraded, got.MessagesTotal == "0", got.SampledAt == nil)
}

type source struct {
	messages, events []services.PublicRanked
	ok               bool
	feed             modulesrpc.FeedBoardReply
	names            map[string]string
}

func (s source) PublicLiveBoard(_ context.Context, name string, _ int64) ([]services.PublicRanked, bool) {
	if name == "messages_processed" {
		return s.messages, s.ok
	}
	return s.events, s.ok
}

func (s source) PublicFeedBoard(context.Context, int) (modulesrpc.FeedBoardReply, error) {
	return s.feed, nil
}

func (s source) AccountState(_ context.Context, id string) (services.AccountState, error) {
	return services.AccountState{Username: s.names[id]}, nil
}

func TestBoardsMergeAndName(t *testing.T) {
	src := source{
		ok:       true,
		messages: []services.PublicRanked{{ID: "1", Count: "50"}, {ID: "2", Count: "50"}},
		events:   []services.PublicRanked{{ID: "2", Count: "9"}, {ID: "3", Count: "4"}},
		feed:     modulesrpc.FeedBoardReply{Total: 7, Ranked: 1, Entries: []modulesrpc.FeedBoardEntry{{BroadcasterID: 1, Name: " Fed ", Count: 3}}},
		names:    map[string]string{"2": "two", "3": "three"},
	}
	boards := stats.Load(context.Background(), src)
	requireAll(t, boards, !boards.Degraded, len(boards.Channels) == 3)
	want := []stats.ChannelTraffic{
		{ID: "2", Name: "two", Messages: "50", Events: "9"},
		{ID: "1", Name: "Fed", Messages: "50", Events: "0"},
		{ID: "3", Name: "three", Messages: "0", Events: "4"},
	}
	for i, row := range want {
		if boards.Channels[i] != row {
			t.Fatalf("row %d: %+v, want %+v", i, boards.Channels[i], row)
		}
	}
	requireAll(t, boards.Feed, boards.Feed.Total == "7", boards.Feed.Entries[0].Name == "Fed")
}

func TestBoardsDegradeWhenALiveBoardIsUnseeded(t *testing.T) {
	boards := stats.Load(context.Background(), source{ok: false})
	requireAll(t, boards, boards.Degraded, len(boards.Channels) == 0)
}
