// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package mcsr

import (
	"context"
	"net/url"
	"slices"
	"strconv"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/internal/domain/overlays/feed"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

func (p *api) history(ctx context.Context, req syncRequest) ([]matchInfo, error) {
	if err := req.admit(ctx); err != nil {
		return nil, err
	}
	var resp matchesResponse
	query := url.Values{"count": {strconv.Itoa(historyLimit)}, "type": {strconv.Itoa(rankedMatch)}, "excludedecay": {"true"}}
	err := p.http.GetJSON(ctx, "/users/"+url.PathEscape(req.Account)+"/matches", query, &resp)
	return resp.Data, err
}

func addMatches(s *feed.RankedFrame, p player, since int64) {
	for _, m := range p.Matches {
		if m.Date < since || len(s.Recent) >= s.Played {
			break
		}
		outcome := matchResult(m, p.User.UUID)
		s.Recent = append(s.Recent, feed.RankedResult{Outcome: outcome, Change: matchEloChange(m.Changes, p.User.UUID)})
		if outcome == "win" && !m.Forfeited {
			s.Best = bestTime(s.Best, m.Result.Time)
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
		if err := p.overlayBudget.Enforce(ctx, p.limiter, req.IsPremium); err != nil {
			return err
		}
		return p.enforceRateLimit(ctx, req.IsPremium)
	}
}

type target struct {
	account string
	stream  string
	snap    snapshot
}

func (t target) frame(p player, best int64) feed.RankedFrame {
	if t.snap.Stream == "" {
		return feed.RankedFrame{Active: true, Elo: p.User.Elo}
	}
	stats := sessionDelta(p.User, t.snap)
	frame := feed.RankedFrame{Active: true, Elo: p.User.Elo, EloChange: stats.EloChange, Wins: stats.Wins, Loses: stats.Loses, Played: stats.Played, Best: best}
	addMatches(&frame, p, t.snap.AtUnix)
	return frame
}

func frameKey(stream string) string { return core.Key(providerName, "frame", stream) }
