// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package stats

import (
	"context"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	BoardSize  = 10
	boardFetch = BoardSize * 3
)

type ChannelTraffic struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Messages string `json:"messages"`
	Events   string `json:"events"`
}

type FeedEntry struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count string `json:"count"`
}

type Feed struct {
	Total   string      `json:"total"`
	Ranked  string      `json:"ranked"`
	Entries []FeedEntry `json:"entries"`
}

type Boards struct {
	Channels []ChannelTraffic `json:"channels"`
	Feed     Feed             `json:"feed"`
	Degraded bool             `json:"degraded"`
}

func EmptyFeed() Feed { return Feed{Total: "0", Ranked: "0", Entries: []FeedEntry{}} }

func Unavailable() Boards {
	return Boards{Channels: []ChannelTraffic{}, Feed: EmptyFeed(), Degraded: true}
}

func counter(raw int64) (string, bool) {
	if raw < 0 {
		return "", false
	}
	return strconv.FormatInt(raw, 10), true
}

func loadFeed(ctx context.Context, src Source) (Feed, bool) {
	reply, err := src.PublicFeedBoard(ctx, BoardSize)
	if err != nil || reply.Error != "" {
		return Feed{}, false
	}
	total, okTotal := counter(reply.Total)
	if reply.Ranked > 1<<63-1 {
		return Feed{}, false
	}
	ranked, okRanked := counter(int64(reply.Ranked))
	if !okTotal || !okRanked {
		return Feed{}, false
	}
	entries := make([]FeedEntry, 0, len(reply.Entries))
	for _, row := range reply.Entries {
		count, ok := counter(row.Count)
		if !ok {
			return Feed{}, false
		}
		entries = append(entries, FeedEntry{ID: strconv.FormatUint(row.BroadcasterID, 10), Name: strings.TrimSpace(row.Name), Count: count})
	}
	return Feed{Total: total, Ranked: ranked, Entries: entries}, true
}

func compareCounts(a, b string) int {
	left, _ := new(big.Int).SetString(a, 10)
	right, _ := new(big.Int).SetString(b, 10)
	return right.Cmp(left)
}

func mergeTraffic(messages, events []rankedCount) []ChannelTraffic {
	rows := []ChannelTraffic{}
	index := map[string]int{}
	add := func(id string) int {
		if i, ok := index[id]; ok {
			return i
		}
		index[id] = len(rows)
		rows = append(rows, ChannelTraffic{ID: id, Messages: "0", Events: "0"})
		return index[id]
	}
	for _, m := range messages {
		i := add(m.id)
		rows[i].Messages = m.count
	}
	for _, e := range events {
		i := add(e.id)
		rows[i].Events = e.count
	}
	slices.SortStableFunc(rows, func(a, b ChannelTraffic) int {
		if byMessages := compareCounts(a.Messages, b.Messages); byMessages != 0 {
			return byMessages
		}
		return compareCounts(a.Events, b.Events)
	})
	return rows
}

type rankedCount struct{ id, count string }

func nameTraffic(ctx context.Context, src Source, rows []ChannelTraffic, known map[string]string) []ChannelTraffic {
	shown := rows[:min(len(rows), BoardSize)]
	var wg sync.WaitGroup
	for i := range shown {
		if name, ok := known[shown[i].ID]; ok {
			shown[i].Name = name
			continue
		}
		wg.Add(1)
		go func(row *ChannelTraffic) {
			defer wg.Done()
			if account, err := src.AccountState(ctx, row.ID); err == nil {
				row.Name = account.Username
			}
		}(&shown[i])
	}
	wg.Wait()
	return shown
}

func readRanked(ctx context.Context, src Source, name string) ([]rankedCount, bool) {
	ranked, ok := src.PublicLiveBoard(ctx, name, boardFetch)
	out := make([]rankedCount, len(ranked))
	for i, r := range ranked {
		out[i] = rankedCount{id: r.ID, count: r.Count}
	}
	return out, ok
}

func knownNames(feed Feed) map[string]string {
	known := map[string]string{}
	for _, entry := range feed.Entries {
		if entry.ID != "" && entry.Name != "" {
			known[entry.ID] = entry.Name
		}
	}
	return known
}

func Load(ctx context.Context, src Source) Boards {
	var feed Feed
	var messages, events []rankedCount
	var feedOK, messagesOK, eventsOK bool
	var wg sync.WaitGroup
	wg.Go(func() { feed, feedOK = loadFeed(ctx, src) })
	wg.Go(func() { messages, messagesOK = readRanked(ctx, src, counterMessage) })
	wg.Go(func() { events, eventsOK = readRanked(ctx, src, counterEvent) })
	wg.Wait()
	trafficOK := messagesOK && eventsOK
	boards := Boards{Channels: []ChannelTraffic{}, Feed: EmptyFeed(), Degraded: !feedOK || !trafficOK}
	if feedOK {
		boards.Feed = feed
	}
	known := knownNames(feed)
	if trafficOK {
		boards.Channels = nameTraffic(ctx, src, mergeTraffic(messages, events), known)
	}
	return boards
}
