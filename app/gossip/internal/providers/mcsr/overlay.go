// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr

import (
	"context"
	"net/url"
	"slices"
	"strconv"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

const historyLimit = 12

type observation struct {
	feed.RankedFrame
	Cursor     int64 `json:"cursor,omitempty"`
	Checked    int64 `json:"checked,omitempty"`
	QuietSince int64 `json:"quiet_since,omitempty"`
}

func (p *api) recentMatches(ctx context.Context, req gossiprpc.Request, after int64) (matchesResponse, error) {
	key := core.Key(providerName, "recent", req.Account+":after:"+strconv.FormatInt(after, 10))
	policy := core.RefreshPolicy{Key: key, TTL: time.Minute, MaxAge: time.Minute, NegativeTTL: time.Minute, Admit: p.overlayAdmission(req)}
	return core.CachedWithin(ctx, p.cache, policy, func(ctx context.Context) (matchesResponse, error) {
		var resp matchesResponse
		query := url.Values{"count": {strconv.Itoa(historyLimit)}, "type": {"2"}, "excludedecay": {"true"}}
		if after > 0 {
			query.Set("after", strconv.FormatInt(after, 10))
		}
		err := p.http.GetJSON(ctx, "/users/"+url.PathEscape(req.Account)+"/matches", query, &resp)
		return resp, err
	})
}

func rankedPlayer(account string, players []matchPlayer) (matchPlayer, bool) {
	self, _, ok := matchSelf(account, players)
	return self, ok && matchPlayerIs(account, self)
}

func addMatches(s *feed.RankedFrame, matches []matchInfo, snap snapshot) {
	for _, m := range matches {
		if m.Date < snap.AtUnix || m.Decayed {
			continue
		}
		self, ok := rankedPlayer(snap.Account, m.Players)
		if !ok {
			continue
		}
		outcome := matchResult(m, self.UUID)
		s.Recent = append(s.Recent, feed.RankedResult{Outcome: outcome, Change: matchEloChange(m.Changes, self.UUID)})
		if outcome == "win" && !m.Forfeited {
			s.Best = bestTime(s.Best, m.Result.Time)
		}
		if len(s.Recent) >= s.Played {
			break
		}
	}
	slices.Reverse(s.Recent)
}

func bestTime(best, ms int64) int64 {
	if ms <= 0 {
		return best
	}
	if best == 0 || ms < best {
		return ms
	}
	return best
}

func (p *api) overlayAdmission(req gossiprpc.Request) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := p.overlayBudget.Enforce(ctx, p.limiter, true); err != nil {
			return err
		}
		return p.enforceRateLimit(ctx, req.IsPremium)
	}
}

func (p *api) overlayUser(ctx context.Context, req gossiprpc.Request) (gossiprpc.McsrUserReply, error) {
	policy := core.RefreshPolicy{Key: userKey(req), TTL: userTTL, NegativeTTL: negativeTTL, MaxAge: time.Minute, Admit: p.overlayAdmission(req)}
	return core.CachedWithin(ctx, p.cache, policy, func(work context.Context) (gossiprpc.McsrUserReply, error) {
		return p.fetchUser(work, req.Account)
	})
}

func (p *api) observe(ctx context.Context, snap snapshot, previous observation) (observation, error) {
	req := gossiprpc.Request{Account: snap.Account, IsPremium: snap.Premium}
	if previous.Cursor > 0 && time.Since(time.Unix(previous.Checked, 0)) < 30*time.Minute {
		return p.increment(ctx, req, previous)
	}
	user, err := p.overlayUser(ctx, req)
	if err != nil {
		return previous, err
	}
	return p.reconcile(ctx, snap, previous, user)
}

func (p *api) reconcile(ctx context.Context, snap snapshot, previous observation, user gossiprpc.McsrUserReply) (observation, error) {
	stats := sessionDelta(user, snap)
	now := time.Now().Unix()
	next := observation{RankedFrame: feed.RankedFrame{Active: true, Elo: user.Elo, EloChange: stats.EloChange, Wins: stats.Wins, Loses: stats.Loses, Played: stats.Played}, Checked: now, QuietSince: previous.QuietSince}
	if next.Played != previous.Played || next.QuietSince == 0 {
		next.QuietSince = now
	}
	if next.Played <= 0 {
		return next, nil
	}
	if previous.Played == next.Played && previous.Cursor > 0 {
		next.Cursor, next.Recent, next.Best = previous.Cursor, previous.Recent, previous.Best
		return next, nil
	}
	return p.rebuild(ctx, snap, next, previous.Best)
}

func (p *api) rebuild(ctx context.Context, snap snapshot, next observation, best int64) (observation, error) {
	req := gossiprpc.Request{Account: snap.Account, IsPremium: snap.Premium}
	matches, err := p.recentMatches(ctx, req, 0)
	if err != nil {
		return next, err
	}
	next.Best = best
	addMatches(&next.RankedFrame, matches.Data, snap)
	if len(next.Recent) == min(historyLimit, next.Played) {
		next.Cursor = matches.Data[0].ID
	}
	return next, nil
}

func (p *api) increment(ctx context.Context, req gossiprpc.Request, previous observation) (observation, error) {
	matches, err := p.recentMatches(ctx, req, previous.Cursor)
	if err != nil || len(matches.Data) == 0 {
		return previous, err
	}
	next := previous
	next.Recent = slices.Clone(previous.Recent)
	if len(matches.Data) >= historyLimit || !next.apply(req.Account, matches.Data) {
		previous.Cursor = 0
		previous.QuietSince = 0
		return previous, nil
	}
	if next.Cursor != previous.Cursor {
		next.QuietSince = time.Now().Unix()
		if err := p.cache.DelJSON(ctx, userKey(req)); err != nil {
			return previous, err
		}
	}
	return next, nil
}

func (o *observation) apply(account string, matches []matchInfo) bool {
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		if m.ID <= o.Cursor {
			continue
		}
		self, ok := rankedPlayer(account, m.Players)
		if !ok {
			return false
		}
		if m.Decayed || !o.score(m, self.UUID) {
			return false
		}
		o.Cursor = m.ID
	}
	return true
}

func (o *observation) score(m matchInfo, id string) bool {
	for _, c := range m.Changes {
		if c.UUID != id || c.Change == nil {
			continue
		}
		if c.Before == nil || *c.Before != o.Elo {
			return false
		}
		o.record(m, feed.RankedResult{Outcome: matchResult(m, id), Change: *c.Change})
		return true
	}
	return false
}

func (o *observation) record(m matchInfo, result feed.RankedResult) {
	o.Elo += result.Change
	o.EloChange += result.Change
	o.Played++
	o.Recent = append(o.Recent, result)
	o.Recent = o.Recent[max(0, len(o.Recent)-historyLimit):]
	switch result.Outcome {
	case "win":
		o.Wins++
		if !m.Forfeited {
			o.Best = bestTime(o.Best, m.Result.Time)
		}
	case "loss":
		o.Loses++
	}
}
