// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr

import (
	"context"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"time"
)

const (
	feedKey      = "gossip:mcsr:feed:state"
	feedClaim    = "gossip:mcsr:feed:claim"
	feedInterval = 5 * time.Second
	feedMaxAge   = time.Minute
	feedPage     = 100
	feedOverlap  = 60
	feedURLs     = 10
	feedBurst    = 10.0
)

type feedState struct {
	Cursor int64 `json:"cursor"`
	Floor  int64 `json:"floor"`
}

func (w *Watch) feedStep(ctx context.Context) (time.Duration, error) {
	work, cancel := context.WithTimeout(ctx, feedInterval-time.Second)
	defer cancel()
	ready, err := w.feedReady(work)
	if err != nil || !ready {
		return time.Second, err
	}
	return time.Second, w.readFeed(work)
}

func (w *Watch) feedReady(ctx context.Context) (bool, error) {
	if held, err := w.held(ctx); held || err != nil {
		return false, err
	}
	if n, err := w.due.Watched(ctx, w.client); n == 0 || err != nil {
		return false, err
	}
	return w.cache.Claim(ctx, feedClaim, feedInterval)
}

func (w *Watch) readFeed(ctx context.Context) error {
	var state feedState
	if _, err := w.cache.GetJSON(ctx, feedKey, &state); err != nil {
		return err
	}
	count := distinctCount(time.Now())
	matches, err := w.matchesAfter(ctx, state.Cursor, count)
	if err != nil {
		w.backoff(ctx, err)
		return err
	}
	if len(matches) == 0 {
		return w.saveFeed(ctx, state)
	}
	newest := matches[0].ID
	if state.Cursor == 0 || len(matches) == count {
		return w.saveFeed(ctx, feedState{Cursor: newest, Floor: newest})
	}
	changed, err := w.fold(ctx, state, matches)
	if err != nil {
		return err
	}
	state.Cursor = newest
	if err := w.saveFeed(ctx, state); err != nil {
		return err
	}
	return w.announce(ctx, changed)
}

func (w *Watch) saveFeed(ctx context.Context, state feedState) error {
	return w.cache.SetJSON(ctx, feedKey, state, feedMaxAge)
}

func distinctCount(at time.Time) int {
	return feedPage - int(at.Unix()/int64(feedInterval/time.Second)%feedURLs)
}

func (w *Watch) matchesAfter(ctx context.Context, cursor int64, count int) ([]matchInfo, error) {
	if err := w.systemBudget.Enforce(ctx, w.limiter, true); err != nil {
		return nil, err
	}
	query := url.Values{"count": {strconv.Itoa(count)}, "includedecay": {"true"}}
	if cursor > 0 {
		query.Set("after", strconv.FormatInt(max(0, cursor-feedOverlap), 10))
	}
	var page matchesResponse
	err := w.http.GetJSON(ctx, "/matches", query, &page)
	return page.Data, err
}

func (w *Watch) fold(ctx context.Context, state feedState, matches []matchInfo) (map[playerID]bool, error) {
	changed := map[playerID]bool{}
	for _, m := range slices.Backward(matches) {
		for _, seat := range m.Players {
			id := playerID(seat.UUID)
			known, err := w.foldPlayer(ctx, state, id, m)
			if err != nil {
				return nil, err
			}
			changed[id] = changed[id] || known
		}
	}
	maps.DeleteFunc(changed, func(_ playerID, known bool) bool { return !known })
	return changed, nil
}

func (w *Watch) foldPlayer(ctx context.Context, state feedState, id playerID, m matchInfo) (bool, error) {
	if m.ID <= state.Cursor {
		return false, w.refreshRank(ctx, id, m)
	}
	if err := w.cache.SetJSON(ctx, id.seen(), m.ID, feedMaxAge); err != nil {
		return false, err
	}
	var p player
	key := id.profile()
	if ok, err := w.cache.GetJSON(ctx, key, &p); !ok || err != nil {
		return false, err
	}
	if p.Cursor < state.Floor || !p.apply(m) {
		return true, w.cache.DelJSON(ctx, key)
	}
	return true, w.cache.SetJSON(ctx, key, p, snapshotTTL)
}

func (w *Watch) refreshRank(ctx context.Context, id playerID, m matchInfo) error {
	var p player
	if ok, err := w.cache.GetJSON(ctx, id.profile(), &p); !ok || err != nil {
		return err
	}
	rank := m.rankOf(id, p.User.Rank)
	if !p.lastPlayed(m) || rank == p.User.Rank {
		return nil
	}
	p.User.Rank = rank
	return w.cache.SetJSON(ctx, id.profile(), p, snapshotTTL)
}

func (w *Watch) announce(ctx context.Context, players map[playerID]bool) error {
	for id := range players {
		if err := w.announcePlayer(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (w *Watch) announcePlayer(ctx context.Context, id playerID) error {
	channels, err := id.channels().Members(ctx, w.client)
	if err != nil {
		return err
	}
	var p player
	current, err := w.cache.GetJSON(ctx, id.profile(), &p)
	if err != nil {
		return err
	}
	for _, channel := range channels {
		if !current {
			err = w.wake(ctx, channel)
		} else {
			err = w.deliver(ctx, channel, p)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (w *Watch) deliver(ctx context.Context, channel string, p player) error {
	t, err := w.target(ctx, channel)
	if err != nil {
		return err
	}
	var id playerID
	if _, err := w.cache.GetJSON(ctx, playerIDKey(t.account), &id); err != nil {
		return err
	}
	if id != p.id() {
		return p.id().channels().Remove(ctx, w.client, channel)
	}
	return w.render(ctx, channel, t, p)
}
