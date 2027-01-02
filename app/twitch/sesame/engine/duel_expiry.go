// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/utils"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"go.uber.org/zap"
)

func (s *ValkeyDuelStore) StartExpiryWatcher(ctx context.Context) {
	pkg_valkey.ExpiryHubOr(s.cfg.Expiry, s.client, 0, s.log).Watch(ctx, s.onExpired, duelDeadlinePrefix)
}

func (s *ValkeyDuelStore) onExpired(ctx context.Context, key string) {
	if !strings.HasPrefix(key, duelDeadlinePrefix) {
		return
	}
	id, ok := parseChannelID(strings.TrimPrefix(key, duelDeadlinePrefix))
	if !ok {
		return
	}
	if s.claimExpiry(ctx, duelKey(duelClaimPrefix, id)) {
		go s.autoResolve(context.WithoutCancel(ctx), id)
	}
}

func parseChannelID(s string) (uint64, bool) {
	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return id, true
}

func (s *ValkeyDuelStore) claimExpiry(ctx context.Context, key string) bool {
	won, _ := pkg_valkey.ClaimOnce(ctx, s.client, key, duelClaimTTL)
	return won
}

func (s *ValkeyDuelStore) autoResolve(ctx context.Context, broadcasterID uint64) {
	dctx, cancel := context.WithTimeout(ctx, duelResolveWindow)
	defer cancel()

	lock, held := s.holdSection(dctx, broadcasterID)
	if !held {
		s.rearm(dctx, broadcasterID)
		return
	}
	defer lock.Release(dctx)

	round, err := s.resumeRound(dctx, broadcasterID)
	if err == nil && round.state == nil {
		return
	}
	if err == nil {
		err = s.autoDecide(dctx, round)
	}
	if err != nil {
		s.log.Warn("duel: round not resolved, stakes held", module.BIDField(broadcasterID), zap.Error(err))
		s.rearm(dctx, broadcasterID)
		return
	}
	payout, err := s.settle(dctx, round)
	if err != nil {
		return
	}
	s.announce(dctx, broadcasterID, func(v duelVoice) string { return duelResultText(v, round.state, payout) })
}

// A duel left without a deadline never resolves, so the marker is retried past the end of the caller's context.
func (s *ValkeyDuelStore) rearm(ctx context.Context, broadcasterID uint64) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), duelResolveWindow)
	defer cancel()

	// The claim delete is required: otherwise the retry expires inside the claim TTL and is dropped.
	spec := pkg_valkey.RearmSpec{
		Marker:      pkg_valkey.Key{Name: duelKey(duelDeadlinePrefix, broadcasterID), TTL: 2 * time.Second},
		MarkerValue: "retry", Forget: duelKey(duelClaimPrefix, broadcasterID),
	}
	err := pkg_valkey.RearmAndForget(ctx, s.client, spec)
	for err != nil && utils.Sleep(ctx, duelRetryPause) == nil {
		err = pkg_valkey.RearmAndForget(ctx, s.client, spec)
	}
	if err != nil {
		s.log.Error("duel: retry not armed, stakes held", module.BIDField(broadcasterID), zap.Error(err))
	}
}

func (s *ValkeyDuelStore) autoDecide(ctx context.Context, round duelRound) error {
	switch {
	case round.state.Result != nil:
		return nil
	case round.state.Kind == DuelChallenge:
		return s.autoAnswer(ctx, round)
	default:
		return s.autoDraw(ctx, round)
	}
}

func (s *ValkeyDuelStore) autoAnswer(ctx context.Context, round duelRound) error {
	if round.pledged() {
		outcome, err := s.collectPledge(ctx, &round)
		if err != nil || outcome == stakeTaken {
			return err
		}
	}
	return s.decideUnplayed(ctx, round, DuelNoShow)
}

func (s *ValkeyDuelStore) autoDraw(ctx context.Context, round duelRound) error {
	m, err := pkg_valkey.HashAll(ctx, s.client, duelKey(duelEntriesPrefix, round.broadcasterID))
	if err != nil {
		return err
	}
	sorted := parseDuelLedger(m)
	if len(sorted) == 0 {
		return s.decideCancel(ctx, round, []DuelStake{round.state.openerStake()})
	}
	total := sumEntries(sorted)
	payout := PickDuelStake(sorted, RollDuel(total))
	payout.Stake = total
	return s.decide(ctx, round, DuelReceipt{
		Outcome: DuelWon, Winner: payout.Login, Pot: total,
		Stakes: ledgerMap(sorted), Digest: DigestDuelPool(sorted),
	}, []DuelStake{payout})
}
