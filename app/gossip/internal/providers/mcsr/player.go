// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr

import (
	"context"
	"slices"
	"strconv"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/valkey"
)

const (
	historyLimit   = 12
	rankedMatch    = 2
	rankMaxAge     = 30 * time.Minute
	settledTTL     = time.Hour
	profileLagSecs = 10
)

type player struct {
	User    gossiprpc.McsrUserReply `json:"user"`
	Cursor  int64                   `json:"cursor"`
	At      int64                   `json:"at"`
	Matches []matchInfo             `json:"matches,omitempty"`
	Last    *matchInfo              `json:"last,omitempty"`
}

type playerID string

func (id playerID) profile() string { return core.Key(providerName, "player", string(id)) }

func (id playerID) seen() string { return core.Key(providerName, "player-seen", string(id)) }

func (id playerID) channels() valkey.FreshMemberSet {
	return valkey.FreshMemberSet{Key: "mcsrwatch:player:" + string(id)}
}

func (p *player) id() playerID { return playerID(p.User.UUID) }

func playerIDKey(account string) string {
	return core.Key(providerName, "player-id", core.CacheID(account))
}

func (w *Watch) tracked(ctx context.Context, account string) (player, bool) {
	if w == nil {
		return player{}, false
	}
	var id playerID
	if ok, _ := w.cache.GetJSON(ctx, playerIDKey(account), &id); !ok {
		return player{}, false
	}
	var state feedState
	if _, err := w.cache.GetJSON(ctx, feedKey, &state); err != nil {
		return player{}, false
	}
	var p player
	if ok, _ := w.cache.GetJSON(ctx, id.profile(), &p); !ok || !state.covers(p) {
		return player{}, false
	}
	return p, true
}

type syncRequest struct {
	gossiprpc.Request
	since snapshot
	admit func(context.Context) error
}

func (w *Watch) sync(ctx context.Context, req syncRequest) (player, error) {
	var state feedState
	if _, err := w.cache.GetJSON(ctx, feedKey, &state); err != nil {
		return player{}, err
	}
	p := player{Cursor: state.Cursor, At: time.Now().Unix()}
	var err error
	if p.User, err = w.freshUser(ctx, req.Request, req.admit); err != nil {
		return p, err
	}
	if req.since.Stream != "" && p.User.Played > req.since.Played {
		if p.Matches, err = w.history(ctx, req); err != nil {
			return p, err
		}
	}
	if err := w.follow(ctx, p.id(), req.ChannelID); err != nil {
		return p, err
	}
	return p, w.adopt(ctx, req.Account, p)
}

func (w *Watch) follow(ctx context.Context, id playerID, channel string) error {
	_, err := id.channels().Add(ctx, w.client, channel, snapshotTTL)
	return err
}

func (w *Watch) adopt(ctx context.Context, account string, p player) error {
	id := p.id()
	if err := w.cache.SetJSON(ctx, playerIDKey(account), id, snapshotTTL); err != nil {
		return err
	}
	if err := w.cache.SetJSON(ctx, id.profile(), p, snapshotTTL); err != nil {
		return err
	}
	// Read seen only after the write above: the feed writes them in the opposite order, or a match is lost.
	var seen int64
	if _, err := w.cache.GetJSON(ctx, id.seen(), &seen); err != nil {
		return err
	}
	if seen > p.Cursor {
		return w.cache.DelJSON(ctx, id.profile())
	}
	return nil
}

func (p *player) apply(m matchInfo) bool {
	if m.ID <= p.Cursor {
		return true
	}
	p.Cursor, p.Last = m.ID, &m
	if m.Type != rankedMatch {
		return true
	}
	c, ok := m.changeOf(p.id())
	if !ok || m.Decayed {
		return false
	}
	p.remember(m)
	if p.counted(m, c) {
		return true
	}
	if *c.Before != p.User.Elo {
		return false
	}
	p.record(m, *c.Change)
	return true
}

func (m matchInfo) changeOf(id playerID) (matchChange, bool) {
	i := slices.IndexFunc(m.Changes, func(c matchChange) bool { return playerID(c.UUID) == id })
	if i < 0 {
		return matchChange{}, false
	}
	c := m.Changes[i]
	return c, c.Before != nil && c.Change != nil
}

func (m matchInfo) rankOf(id playerID, known int) int {
	for _, seat := range m.Players {
		if playerID(seat.UUID) == id && seat.EloRank != nil {
			return *seat.EloRank
		}
	}
	return known
}

func (p *player) counted(m matchInfo, c matchChange) bool {
	if m.Date < p.At-profileLagSecs {
		return true
	}
	if *c.Change == 0 {
		return m.Date <= p.At
	}
	return *c.Before+*c.Change == p.User.Elo
}

func (p *player) lastPlayed(m matchInfo) bool { return p.Last != nil && p.Last.ID == m.ID }

func (p *player) remember(m matchInfo) {
	if slices.ContainsFunc(p.Matches, func(known matchInfo) bool { return known.ID == m.ID }) {
		return
	}
	p.Matches = slices.Insert(p.Matches, 0, m)
	p.Matches = p.Matches[:min(len(p.Matches), historyLimit)]
}

func (p *player) record(m matchInfo, change int) {
	u := &p.User
	p.At = max(p.At, m.Date)
	u.Elo += change
	u.Played++
	u.Rank = m.rankOf(p.id(), u.Rank)
	switch matchResult(m, u.UUID) {
	case "win":
		u.Wins++
		if !m.Forfeited {
			u.BestTimeMS = bestTime(u.BestTimeMS, m.Result.Time)
		}
	case "loss":
		u.Loses++
	}
}

func (p *api) settled(ctx context.Context, id, account string, ttl time.Duration) (string, time.Duration) {
	t, ok := p.watch.tracked(ctx, account)
	if !ok {
		return id, ttl
	}
	return id + "@" + strconv.FormatInt(t.Cursor, 10), settledTTL
}
