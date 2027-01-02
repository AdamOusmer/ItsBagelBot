// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"cmp"
	"context"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/pkg/codec"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const duelStakePrefix = "duel:stake:"

type duelPledge struct {
	DuelStake
	Message string `json:"message"`
}

func (p DuelParty) pledge(amount int64) *duelPledge {
	return &duelPledge{DuelStake: p.stake(amount), Message: cmp.Or(p.Message, uuid.NewString())}
}

func (p *duelPledge) key() string { return duelStakePrefix + p.Message }

type stakeOutcome uint8

const (
	stakeRefused stakeOutcome = iota
	stakeUnknown
	stakeShort
	stakeTaken
)

func (r duelRound) pledged() bool { return r.state != nil && r.state.Pledge != nil }

func (r duelRound) awaitsSeat() bool {
	return r.pledged() && !r.state.answeredBy(r.state.Pledge.DuelStake)
}

func duelDocument(broadcasterID uint64) pkg_valkey.CASDocument {
	return pkg_valkey.CASDocument{Key: duelKey(duelStatePrefix, broadcasterID), TTL: duelStateTTL}
}

// Store the stake in the round before its points move, or an interrupted command loses them.
func (s *ValkeyDuelStore) takeStake(ctx context.Context, round *duelRound, pledge *duelPledge) (stakeOutcome, error) {
	if !round.pledged() {
		fresh, err := s.storePledge(ctx, round, pledge)
		if err != nil || !fresh {
			return stakeRefused, err
		}
	}
	return s.collectPledge(ctx, round)
}

func (s *ValkeyDuelStore) storePledge(ctx context.Context, round *duelRound, pledge *duelPledge) (bool, error) {
	round.state.Pledge = pledge
	next, err := codec.MarshalToString(round.state)
	if err != nil {
		return false, err
	}
	expected := round.replaces[0]
	round.replaces = []string{next}
	receipt := pkg_valkey.Key{Name: pledge.key(), TTL: duelReceiptTTL}
	return duelDocument(round.broadcasterID).UpdateOnce(ctx, s.client, receipt, func(raw string) (string, error) {
		if raw != expected {
			return "", errDuelRoundChanged
		}
		return next, nil
	})
}

func (s *ValkeyDuelStore) collectPledge(ctx context.Context, round *duelRound) (stakeOutcome, error) {
	pledge := round.state.Pledge
	outcome, err := s.debit(ctx, *round, pledge)
	if err != nil {
		return outcome, err
	}
	round.state.Pledge = nil
	switch {
	case outcome == stakeTaken:
		err = s.placeStake(ctx, round, pledge.DuelStake)
	case pledge.ViewerID == round.state.OpenerID:
		err = s.dropRound(ctx, round)
	default:
		err = s.saveRound(ctx, round)
	}
	return outcome, err
}

func (s *ValkeyDuelStore) debit(ctx context.Context, round duelRound, pledge *duelPledge) (stakeOutcome, error) {
	found, spent, err := s.cfg.Wallet.Debit(ctx, PointDebit{
		BroadcasterID: round.broadcasterID, ViewerID: pledge.ViewerID, ViewerLogin: pledge.Login, Value: pledge.Stake,
		Key: pledge.key(), AccountCreatedAt: round.state.Instance,
	})
	switch {
	case permanentCreditError(err):
		s.log.Warn("duel: stake refused", module.BIDField(round.broadcasterID), zap.String("login", pledge.Login),
			zap.Int64("amount", pledge.Stake), zap.Error(err))
		return stakeRefused, nil
	case err != nil:
		return stakeRefused, err
	case !found:
		return stakeUnknown, nil
	case !spent:
		return stakeShort, nil
	default:
		return stakeTaken, nil
	}
}

func (s *ValkeyDuelStore) placeStake(ctx context.Context, round *duelRound, stake DuelStake) error {
	if round.state.answeredBy(stake) {
		receipt, winner := flipChallenge(round.state)
		return s.decide(ctx, *round, receipt, []DuelStake{winner})
	}
	if round.state.Kind == DuelPot {
		seat := pkg_valkey.HashField{Key: duelKey(duelEntriesPrefix, round.broadcasterID), Field: stake.ledgerField()}
		if err := seat.Write(ctx, s.client, pkg_valkey.HashWrite{Value: stake.ledgerValue(), TTL: duelStateTTL}); err != nil {
			return err
		}
	}
	return s.saveRound(ctx, round)
}

func (s *ValkeyDuelStore) saveRound(ctx context.Context, round *duelRound) error {
	next, err := codec.MarshalToString(round.state)
	if err != nil {
		return err
	}
	saved, err := duelDocument(round.broadcasterID).Swap(ctx, s.client, round.replaces[0], next)
	if err == nil && !saved {
		return errDuelRoundChanged
	}
	round.replaces = []string{next}
	return err
}

func (s *ValkeyDuelStore) dropRound(ctx context.Context, round *duelRound) error {
	round.state = nil
	return pkg_valkey.DelKeys(ctx, s.client,
		duelKey(duelStatePrefix, round.broadcasterID), duelKey(duelDeadlinePrefix, round.broadcasterID))
}
