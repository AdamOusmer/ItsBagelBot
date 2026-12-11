// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/internal/domain/automation"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
	autocore "ItsBagelBot/pkg/automation"
)

const (
	overrideReady   = "ready"
	overrideCooling = "cooling"
	maxTimerSpan    = automation.MaxCooldownSeconds * time.Second
)

type rehearsalTimers struct {
	run        *rehearsalRun
	live       map[string]time.Time
	seeded     map[string]time.Time
	countdowns map[string]time.Time
}

func newRehearsalTimers(run *rehearsalRun, seed *autocore.StateSeed) *rehearsalTimers {
	t := &rehearsalTimers{
		run: run, live: map[string]time.Time{}, seeded: map[string]time.Time{}, countdowns: map[string]time.Time{},
	}
	if seed == nil {
		return t
	}
	for key, ms := range seed.Cooldowns {
		t.seeded[seedWindowKey(key, run.id)] = run.base.Add(time.Duration(ms) * time.Millisecond)
	}
	for name, ms := range seed.Countdowns {
		t.countdowns[strings.ToLower(name)] = run.base.Add(time.Duration(ms) * time.Millisecond)
	}
	return t
}

func seedWindowKey(key, automationID string) string {
	bid := strconv.FormatUint(rehearsalBroadcaster, 10)
	head, rest, _ := strings.Cut(key, ":")
	switch {
	case head == "global":
		return "cooldown:auto:" + bid + ":" + automationID + ordinalText(rest)
	case head == "viewer" && rest != "":
		viewer, ordinal, _ := strings.Cut(rest, ":")
		return "cooldown:autouser:" + bid + ":" + viewer + ":" + automationID + ordinalText(ordinal)
	}
	return automation.LongCooldownNamedKey(rehearsalBroadcaster, strings.ToLower(strings.TrimPrefix(key, "named:")))
}

func ordinalText(ordinal string) string {
	if ordinal == "" {
		return ""
	}
	return ":" + ordinal
}

func (t *rehearsalTimers) expiry(key string) time.Time {
	if until, found := t.live[key]; found {
		return until
	}
	if t.run.overrides[t.run.at] == overrideReady {
		return time.Time{}
	}
	return t.seeded[key]
}

func (t *rehearsalTimers) claimCooldownWindows(_ context.Context, _ uint64, windows []CooldownWindow) (bool, error) {
	if t.run.overrides[t.run.at] == overrideCooling {
		return false, nil
	}
	now := t.run.now
	for _, window := range windows {
		if t.expiry(window.Key).After(now) {
			return false, nil
		}
	}
	for _, window := range windows {
		t.live[window.Key] = now.Add(window.TTL)
	}
	return true, nil
}

func (t *rehearsalTimers) windowsLeft(_ context.Context, _ uint64, windows []CooldownWindow) ([]time.Duration, error) {
	cooling := t.run.overrides[t.run.at] == overrideCooling
	var longest time.Duration
	for _, window := range windows {
		left := t.expiry(window.Key).Sub(t.run.now)
		if cooling {
			left = window.TTL
		}
		longest = max(longest, left)
	}
	if longest <= 0 {
		return nil, nil
	}
	return []time.Duration{longest}, nil
}

func (t *rehearsalTimers) ClaimLongCooldowns(ctx context.Context, claim LongCooldownClaim) (LongCooldownHold, bool, error) {
	won, err := t.claimCooldownWindows(ctx, claim.BroadcasterID, claim.Windows)
	return LongCooldownHold{BroadcasterID: claim.BroadcasterID}, won, err
}

func (t *rehearsalTimers) ReleaseLongCooldowns(context.Context, LongCooldownHold) error { return nil }

func (t *rehearsalTimers) PeekLongCooldowns(context.Context, LongCooldownClaim) ([]modulesrpc.CooldownWindow, error) {
	return nil, nil
}

func (t *rehearsalTimers) ExtendLongCooldown(_ context.Context, _ uint64, key string, addSeconds int64) (int64, bool, bool, error) {
	until, found, capped := t.extended(t.expiry(key), addSeconds)
	if !found {
		return 0, false, false, nil
	}
	t.live[key] = until
	return until.UnixMilli(), true, capped, nil
}

func (t *rehearsalTimers) extended(until time.Time, addSeconds int64) (time.Time, bool, bool) {
	now := t.run.now
	if !until.After(now) {
		return time.Time{}, false, false
	}
	next, limit := until.Add(time.Duration(addSeconds)*time.Second), now.Add(maxTimerSpan)
	if next.After(limit) {
		return limit, true, true
	}
	return next, true, false
}

func (t *rehearsalTimers) ResetLongCooldown(_ context.Context, ref NamedCooldownRef) error {
	t.live[automation.LongCooldownNamedKey(ref.BroadcasterID, ref.Name)] = time.Time{}
	return nil
}

func (t *rehearsalTimers) StartCountdown(_ context.Context, m CountdownMutation) (CountdownResult, error) {
	span := min(time.Duration(m.Seconds)*time.Second, maxTimerSpan)
	until := t.run.now.Add(span)
	t.countdowns[m.Ref.Name] = until
	return CountdownResult{Found: true, Capped: span < time.Duration(m.Seconds)*time.Second, ExpiresAtMS: until.UnixMilli()}, nil
}

func (t *rehearsalTimers) AddCountdown(_ context.Context, m CountdownMutation) (CountdownResult, error) {
	until, found, capped := t.extended(t.countdowns[m.Ref.Name], m.Seconds)
	if found {
		t.countdowns[m.Ref.Name] = until
	}
	return CountdownResult{Found: found, Capped: capped, ExpiresAtMS: until.UnixMilli()}, nil
}

func (t *rehearsalTimers) StopCountdown(_ context.Context, m CountdownMutation) (CountdownResult, error) {
	until := t.countdowns[m.Ref.Name]
	if !until.After(t.run.now) {
		return CountdownResult{}, nil
	}
	delete(t.countdowns, m.Ref.Name)
	return CountdownResult{Found: true, ExpiresAtMS: until.UnixMilli()}, nil
}

func (t *rehearsalTimers) PeekCountdown(_ context.Context, ref CountdownRef) (CountdownResult, error) {
	until := t.countdowns[ref.Name]
	return CountdownResult{Found: until.After(t.run.now), ExpiresAtMS: until.UnixMilli()}, nil
}

func (t *rehearsalTimers) ClaimCountdown(context.Context) (CountdownDue, bool, error) {
	return CountdownDue{}, false, nil
}

func (t *rehearsalTimers) AckCountdown(context.Context, CountdownDue) error { return nil }

func (t *rehearsalTimers) ProgressCountdown(context.Context, CountdownDue, CountdownCheckpoint) error {
	return nil
}
