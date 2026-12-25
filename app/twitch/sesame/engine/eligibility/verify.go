// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package eligibility

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine/draw"
)

type Follows interface {
	FollowedAt(ctx context.Context, channel, viewer uint64) (time.Time, bool, error)
}

var ErrFollowScope = errors.New("eligibility: missing followers scope")

type Accounts interface {
	CreatedAt(ctx context.Context, viewer uint64) (time.Time, bool, error)
}

type WinnerLookup struct {
	Channel, Viewer uint64
	ExceptRound     draw.RoundID
	Since           time.Time
}

type Winners interface {
	WonSince(context.Context, WinnerLookup) (bool, error)
}

type Member struct {
	Channel, Viewer uint64
	ExceptRound     draw.RoundID
}

type candidate struct {
	Member
	now time.Time
}

type drawRule struct {
	enabled bool
	days    int
	missing Reason
	age     Reason
	lookup  func(context.Context) (time.Time, bool, error)
}

func (c *Checker) Verify(ctx context.Context, chk draw.Check) (draw.Verdict, error) {
	if chk.Round.Terms.Kind != draw.KindGiveaway {
		return draw.Verdict{Pass: true}, nil
	}
	viewer, err := strconv.ParseUint(string(chk.Viewer), 10, 64)
	if err != nil || viewer == 0 {
		return draw.Verdict{}, fmt.Errorf("eligibility: invalid viewer id %q", chk.Viewer)
	}
	rules, err := Parse(chk.Round.Terms.Rules)
	if err != nil {
		return draw.Verdict{}, err
	}
	return c.Check(ctx, rules, Member{Channel: uint64(chk.Round.Channel), Viewer: viewer, ExceptRound: chk.Round.ID})
}

func (c *Checker) Check(ctx context.Context, rules Rules, m Member) (draw.Verdict, error) {
	if rules == (Rules{}) {
		return draw.Verdict{Pass: true}, nil
	}
	entry := candidate{m, c.ports.Now()}
	return verifyRules(ctx, entry.now, c.drawRules(rules, entry))
}

func verifyRules(ctx context.Context, now time.Time, rules []drawRule) (draw.Verdict, error) {
	for _, rule := range rules {
		if !rule.enabled {
			continue
		}
		result, err := rule.verify(ctx, now)
		if err != nil || !result.Pass {
			return result, err
		}
	}
	return draw.Verdict{Pass: true}, nil
}

func (c *Checker) drawRules(r Rules, entry candidate) []drawRule {
	return []drawRule{
		{enabled: r.FollowersOnly || r.MinFollowDays > 0, days: r.MinFollowDays, missing: ReasonFollow, age: ReasonFollowAge,
			lookup: func(ctx context.Context) (time.Time, bool, error) {
				return c.ports.Follows.FollowedAt(ctx, entry.Channel, entry.Viewer)
			}},
		{enabled: r.MinAccountDays > 0, days: r.MinAccountDays, missing: ReasonAccountAge, age: ReasonAccountAge,
			lookup: func(ctx context.Context) (time.Time, bool, error) {
				return c.ports.Accounts.CreatedAt(ctx, entry.Viewer)
			}},
		{enabled: r.SkipWinnersDays > 0, days: r.SkipWinnersDays, missing: ReasonRecentWinner,
			lookup: func(ctx context.Context) (time.Time, bool, error) {
				won, err := c.ports.Winners.WonSince(ctx, WinnerLookup{Channel: entry.Channel, Viewer: entry.Viewer,
					ExceptRound: entry.ExceptRound, Since: entry.now.Add(-daySpan(r.SkipWinnersDays))})
				return time.Time{}, !won, err
			}},
	}
}

func (r drawRule) verify(ctx context.Context, now time.Time) (draw.Verdict, error) {
	at, found, err := r.lookup(ctx)
	switch {
	case errors.Is(err, ErrFollowScope):
		return draw.Verdict{Reason: string(ReasonScope)}, nil
	case err != nil:
		return draw.Verdict{}, err
	case !found:
		return r.failure(r.missing), nil
	case r.age != "" && !meetsAge(now, at, r.days):
		return r.failure(r.age), nil
	default:
		return draw.Verdict{Pass: true}, nil
	}
}

func (r drawRule) failure(reason Reason) draw.Verdict {
	result := draw.Verdict{Reason: string(reason)}
	if reason != ReasonFollow {
		result.Detail = map[string]string{"need": strconv.Itoa(r.days)}
	}
	return result
}

func meetsAge(now, at time.Time, days int) bool {
	return days == 0 || (!at.IsZero() && now.Sub(at) >= daySpan(days))
}

func daySpan(days int) time.Duration { return time.Duration(days) * 24 * time.Hour }
