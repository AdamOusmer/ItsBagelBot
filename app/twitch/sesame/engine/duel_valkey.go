// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/analytics"
	"ItsBagelBot/internal/utils"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/pkg/codec"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

const (
	duelDeadlinePrefix = "duel:deadline:"
	duelStatePrefix    = "duel:state:"
	duelEntriesPrefix  = "duel:entries:"
	duelClaimPrefix    = "duel:claim:"
	duelDrawPrefix     = "duel:draw:"
	duelSnapPrefix     = "duel:snap:"
	duelLastPrefix     = "duel:last:"
)

const (
	duelClaimTTL    = 5 * time.Second
	duelDrawLockTTL = 10 * time.Second
	duelStateTTL    = 12 * time.Hour
	duelReceiptTTL  = 24 * time.Hour

	duelResolveWindow = 30 * time.Second

	// Must stay well under duelDrawLockTTL, or a late close can delete the next duel.
	duelCloseWindow = 4 * time.Second
	duelRetryPause  = 100 * time.Millisecond
)

var errDuelRoundChanged = errors.New("duel: the round changed before its result was stored")

type DuelKind string

const (
	DuelPot       DuelKind = "pot"
	DuelChallenge DuelKind = "challenge"
)

type DuelState struct {
	Kind        DuelKind     `json:"kind"`
	Opener      string       `json:"opener"`
	OpenerID    uint64       `json:"opener_id,omitempty"`
	OpenerStake int64        `json:"opener_stake"`
	Challenged  string       `json:"challenged,omitempty"`
	ChallengeID uint64       `json:"challenged_id,omitempty"`
	OpenedAt    int64        `json:"opened_at"`
	Instance    int64        `json:"instance,omitempty"`
	Pledge      *duelPledge  `json:"pledge,omitempty"`
	Result      *DuelReceipt `json:"result,omitempty"`
	Owed        []DuelStake  `json:"owed,omitempty"`
}

type DuelOutcome string

const (
	DuelWon      DuelOutcome = "won"
	DuelCanceled DuelOutcome = "cancelled"
	DuelDeclined DuelOutcome = "declined"
	DuelNoShow   DuelOutcome = "no_show"
)

type DuelReceipt struct {
	Outcome    DuelOutcome      `json:"outcome"`
	Winner     string           `json:"winner,omitempty"`
	Loser      string           `json:"loser,omitempty"`
	RefundTo   string           `json:"refund_to,omitempty"`
	Pot        int64            `json:"pot"`
	Stakes     map[string]int64 `json:"stakes,omitempty"`
	Digest     string           `json:"digest,omitempty"`
	SnapKey    string           `json:"snap_key,omitempty"`
	ResolvedAt int64            `json:"resolved_at"`
}

type DuelWallet interface {
	Debit(ctx context.Context, debit PointDebit) (found, spent bool, err error)
	Credit(ctx context.Context, credit PointCredit) (balance int64, err error)
}

type DuelOpenSpec struct {
	Kind             DuelKind
	Opener           DuelParty
	Challenged       DuelParty
	Stake            int64
	PotSeconds       int64
	ChallengeSeconds int64
}

type DuelOpenResult struct {
	Started bool
	Busy    bool
	Short   bool
	Unknown bool
}

type DuelJoinResult struct {
	Open             bool
	Joined           bool
	Already          bool
	Short            bool
	Unknown          bool
	Busy             bool
	ChallengePending bool
	Pot              int64
	Entrants         int64
}

type DuelAcceptResult struct {
	Found     bool
	WrongUser bool
	Busy      bool
	Short     bool
	Unknown   bool
	Accepted  bool
	Unpaid    bool
	Winner    string
	Loser     string
	Pot       int64
	Stake     int64
	Balance   int64
}

type DuelDeclineResult struct {
	Found     bool
	WrongUser bool
	Busy      bool
	Declined  bool
	Opener    string
	Refund    int64
}

type DuelCancelResult struct {
	Found     bool
	Allowed   bool
	Busy      bool
	Cancelled bool
	Refunded  int64
	Total     int64
}

type DuelStatus struct {
	Open        bool
	Settling    bool
	Kind        DuelKind
	Opener      string
	Challenged  string
	Stake       int64
	Pot         int64
	Entrants    int64
	SecondsLeft int64
}

type DuelStore interface {
	Open(ctx context.Context, broadcasterID uint64, spec DuelOpenSpec) (DuelOpenResult, error)
	Join(ctx context.Context, broadcasterID uint64, who DuelParty, stake int64) (DuelJoinResult, error)
	Accept(ctx context.Context, broadcasterID uint64, who DuelParty) (DuelAcceptResult, error)
	Decline(ctx context.Context, broadcasterID uint64, who DuelParty) (DuelDeclineResult, error)
	Cancel(ctx context.Context, broadcasterID uint64, who DuelParty, moderator bool) (DuelCancelResult, error)
	Status(ctx context.Context, broadcasterID uint64) (DuelStatus, error)
	StartExpiryWatcher(ctx context.Context)
}

type DuelConfig struct {
	AnnouncementConfig
	Wallet DuelWallet
	Expiry *pkg_valkey.ExpiryHub
}

type ValkeyDuelStore struct {
	analytics *analytics.Recorder
	client    valkey.Client
	cfg       DuelConfig
	log       *zap.Logger

	closeWindow time.Duration
}

func NewValkeyDuelStore(client valkey.Client, cfg DuelConfig, log *zap.Logger) *ValkeyDuelStore {
	if log == nil {
		log = zap.NewNop()
	}
	return &ValkeyDuelStore{client: pkg_valkey.Primary(client), cfg: cfg, log: log, closeWindow: duelCloseWindow}
}

func (s *ValkeyDuelStore) holdSection(ctx context.Context, broadcasterID uint64) (pkg_valkey.OwnerLock, bool) {
	lock := pkg_valkey.NewOwnerLock(s.client, duelKey(duelDrawPrefix, broadcasterID), uuid.NewString())
	won, err := lock.Acquire(ctx, duelDrawLockTTL)
	return lock, err == nil && won
}

func (s *ValkeyDuelStore) Open(ctx context.Context, broadcasterID uint64, spec DuelOpenSpec) (DuelOpenResult, error) {
	res := DuelOpenResult{}

	seconds, err := prepareDuelOpen(spec)
	if err != nil {
		return res, err
	}
	lock, held := s.holdSection(ctx, broadcasterID)
	if !held {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)

	running, err := s.clearTable(ctx, broadcasterID)
	if err != nil {
		return res, err
	}
	won, err := s.claimDeadline(ctx, broadcasterID, spec.Kind, seconds)
	if err != nil {
		return res, err
	}
	// Keep the deadline claimed over a running round: its expiry is what pays out the stakes.
	if !won || running {
		res.Busy = true
		return res, nil
	}
	return s.install(ctx, broadcasterID, spec)
}

func (s *ValkeyDuelStore) clearTable(ctx context.Context, broadcasterID uint64) (running bool, err error) {
	_, running, err = pkg_valkey.ReadString(ctx, s.client, duelKey(duelStatePrefix, broadcasterID))
	if err != nil || running {
		return running, err
	}
	if err := s.refundLeftoverStakes(ctx, broadcasterID); err != nil {
		return false, err
	}
	return false, s.releaseSlot(ctx, broadcasterID)
}

func (s *ValkeyDuelStore) claimDeadline(ctx context.Context, broadcasterID uint64, kind DuelKind, seconds int64) (bool, error) {
	return pkg_valkey.NewOwnerLock(s.client, duelKey(duelDeadlinePrefix, broadcasterID), string(kind)).
		Acquire(ctx, time.Duration(seconds)*time.Second)
}

func (s *ValkeyDuelStore) install(ctx context.Context, broadcasterID uint64, spec DuelOpenSpec) (DuelOpenResult, error) {
	instance, err := loyaltyAccountInstance(ctx, s.cfg.Runtime, broadcasterID)
	if err != nil {
		return DuelOpenResult{}, err
	}
	round := duelRound{broadcasterID: broadcasterID, replaces: []string{""}, state: &DuelState{
		Kind: spec.Kind, Opener: spec.Opener.Login, OpenerID: spec.Opener.ID, OpenerStake: spec.Stake,
		Challenged: spec.Challenged.Login, ChallengeID: spec.Challenged.ID, OpenedAt: time.Now().UnixMicro(),
		Instance: instance,
	}}
	outcome, err := s.takeStake(ctx, &round, spec.Opener.pledge(spec.Stake))
	if err != nil {
		return DuelOpenResult{}, err
	}
	return DuelOpenResult{Started: outcome == stakeTaken, Short: outcome == stakeShort, Unknown: outcome == stakeUnknown}, nil
}

func (s *ValkeyDuelStore) refundLeftoverStakes(ctx context.Context, broadcasterID uint64) error {
	ledger, err := pkg_valkey.HashAll(ctx, s.client, duelKey(duelEntriesPrefix, broadcasterID))
	if err != nil || len(ledger) == 0 {
		return err
	}
	instance, err := loyaltyAccountInstance(ctx, s.cfg.Runtime, broadcasterID)
	if err != nil {
		return err
	}
	if _, err := s.claimDeadline(ctx, broadcasterID, DuelPot, DuelDefaultPotSeconds); err != nil {
		return err
	}
	round := duelRound{
		broadcasterID: broadcasterID, replaces: []string{""},
		state: &DuelState{Kind: DuelPot, OpenedAt: time.Now().UnixMicro(), Instance: instance},
	}
	if err := s.decideCancel(ctx, round, parseDuelLedger(ledger)); err != nil {
		return err
	}
	_, err = s.settle(ctx, round)
	return err
}

func (s *ValkeyDuelStore) releaseSlot(ctx context.Context, broadcasterID uint64) error {
	return pkg_valkey.DelKeys(ctx, s.client, duelKey(duelDeadlinePrefix, broadcasterID))
}

func (s *ValkeyDuelStore) Join(ctx context.Context, broadcasterID uint64, who DuelParty, stake int64) (DuelJoinResult, error) {
	res := DuelJoinResult{}
	if stake <= 0 || stake > DuelMaxStake {
		return res, fmt.Errorf("duel: join stake invalid (%d)", stake)
	}

	round, lock, busy := s.beginResolution(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
	if round.state == nil {
		return res, nil
	}
	res.Open = true
	if round.state.Kind != DuelPot {
		res.ChallengePending = true
		return res, nil
	}
	return s.joinPot(ctx, round, who.pledge(stake), res)
}

func (s *ValkeyDuelStore) joinPot(ctx context.Context, round duelRound, pledge *duelPledge, res DuelJoinResult) (DuelJoinResult, error) {
	seats, err := pkg_valkey.HashAll(ctx, s.client, duelKey(duelEntriesPrefix, round.broadcasterID))
	if err != nil {
		return res, err
	}
	if _, seated := seats[pledge.ledgerField()]; seated {
		res.Already = true
		return s.joinTotals(ctx, round.broadcasterID, res)
	}
	outcome, err := s.takeStake(ctx, &round, pledge)
	if err != nil {
		return res, err
	}
	res.Joined, res.Short, res.Unknown = outcome == stakeTaken, outcome == stakeShort, outcome == stakeUnknown
	return s.joinTotals(ctx, round.broadcasterID, res)
}

type poolSummary struct {
	entrants int64
	pot      int64
}

func (s *ValkeyDuelStore) joinTotals(ctx context.Context, broadcasterID uint64, res DuelJoinResult) (DuelJoinResult, error) {
	pool, err := s.readLedger(ctx, broadcasterID)
	if err != nil {
		return res, err
	}
	res.Entrants = pool.entrants
	res.Pot = pool.pot
	return res, nil
}

func (s *ValkeyDuelStore) readLedger(ctx context.Context, broadcasterID uint64) (poolSummary, error) {
	m, err := pkg_valkey.HashAll(ctx, s.client, duelKey(duelEntriesPrefix, broadcasterID))
	if err != nil {
		return poolSummary{}, err
	}
	stakes := parseDuelLedger(m)
	return poolSummary{entrants: int64(len(stakes)), pot: sumEntries(stakes)}, nil
}

func (s *ValkeyDuelStore) resumeRound(ctx context.Context, broadcasterID uint64) (duelRound, error) {
	round, err := s.readRound(ctx, broadcasterID)
	if err != nil || !round.awaitsSeat() {
		return round, err
	}
	_, err = s.collectPledge(ctx, &round)
	return round, err
}

func (s *ValkeyDuelStore) readRound(ctx context.Context, broadcasterID uint64) (duelRound, error) {
	round := duelRound{broadcasterID: broadcasterID}
	raw, found, err := pkg_valkey.ReadString(ctx, s.client, duelKey(duelStatePrefix, broadcasterID))
	if err != nil || !found {
		return round, err
	}
	st := DuelState{}
	if err := codec.UnmarshalFromString(raw, &st); err != nil {
		return round, err
	}
	if st.Instance == 0 {
		st.Instance, err = loyaltyAccountInstance(ctx, s.cfg.Runtime, broadcasterID)
	}
	if err == nil {
		_, err = s.claimDeadline(ctx, broadcasterID, st.Kind, DuelDefaultPotSeconds)
	}
	round.state, round.replaces = &st, []string{raw}
	return round, err
}

func (s *ValkeyDuelStore) beginResolution(ctx context.Context, broadcasterID uint64) (duelRound, pkg_valkey.OwnerLock, bool) {
	round, lock, busy := s.beginAnswer(ctx, broadcasterID)
	if busy || !round.pledged() {
		return round, lock, busy
	}
	_ = lock.Release(ctx)
	return round, lock, true
}

func (s *ValkeyDuelStore) beginAnswer(ctx context.Context, broadcasterID uint64) (duelRound, pkg_valkey.OwnerLock, bool) {
	lock, held := s.holdSection(ctx, broadcasterID)
	if !held {
		return duelRound{}, lock, true
	}
	round, err := s.resumeRound(ctx, broadcasterID)
	switch {
	case err != nil:
		s.log.Warn("duel: round not resumed", module.BIDField(broadcasterID), zap.Error(err))
	case round.state == nil || round.state.Result == nil:
		return round, lock, false
	}
	_ = lock.Release(ctx)
	return round, lock, true
}

func (s *ValkeyDuelStore) Accept(ctx context.Context, broadcasterID uint64, who DuelParty) (DuelAcceptResult, error) {
	res := DuelAcceptResult{}
	round, lock, busy := s.beginAnswer(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
	st := round.state
	if st == nil {
		return res, nil
	}
	res.Found = true
	if !challengeAddressed(st, who) {
		res.WrongUser = true
		return res, nil
	}

	outcome, err := s.takeStake(ctx, &round, who.pledge(st.OpenerStake))
	if err != nil {
		return res, err
	}
	res.Accepted, res.Short, res.Unknown = outcome == stakeTaken, outcome == stakeShort, outcome == stakeUnknown
	if !res.Accepted {
		return res, nil
	}

	payout, _ := s.settle(ctx, round)
	res.Unpaid = payout.entries == 0
	res.Winner, res.Loser, res.Pot, res.Stake = st.Result.Winner, st.Result.Loser, st.Result.Pot, st.OpenerStake
	res.Balance = payout.balance
	return res, nil
}

func flipChallenge(st *DuelState) (DuelReceipt, DuelStake) {
	winner, loser, pot := st.challengedParty(), st.openerParty(), st.OpenerStake*2
	if FlipDuelCoin() {
		winner, loser = loser, winner
	}
	return DuelReceipt{Outcome: DuelWon, Winner: winner.Login, Loser: loser.Login, Pot: pot}, winner.stake(pot)
}

func challengeAddressed(st *DuelState, who DuelParty) bool {
	return st.Kind == DuelChallenge && st.challengedParty().is(who)
}

func (s *ValkeyDuelStore) Decline(ctx context.Context, broadcasterID uint64, who DuelParty) (DuelDeclineResult, error) {
	res := DuelDeclineResult{}
	round, lock, busy := s.beginResolution(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
	st := round.state
	if st == nil {
		return res, nil
	}
	res.Found = true
	if !challengeAddressed(st, who) {
		res.WrongUser = true
		return res, nil
	}

	if err := s.decideUnplayed(ctx, round, DuelDeclined); err != nil {
		return res, err
	}
	payout, err := s.settle(ctx, round)
	if err != nil {
		return DuelDeclineResult{Busy: true}, nil
	}
	res.Declined = true
	res.Opener = st.Opener
	res.Refund = payout.points
	return res, nil
}

func (s *ValkeyDuelStore) Cancel(ctx context.Context, broadcasterID uint64, who DuelParty, moderator bool) (DuelCancelResult, error) {
	res := DuelCancelResult{}
	round, lock, busy := s.beginResolution(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
	st := round.state
	if st == nil {
		return res, nil
	}
	res.Found = true
	if !moderator && !st.openerParty().is(who) {
		return res, nil
	}

	entries, err := s.escrowedStakes(ctx, broadcasterID, st)
	if err != nil {
		// A ledger read failure must not become an opener-only refund; leave the duel alive.
		s.log.Warn("duel: cancel ledger read failed", module.BIDField(broadcasterID), zap.Error(err))
		return res, err
	}

	if err := s.decideCancel(ctx, round, entries); err != nil {
		return res, err
	}
	payout, err := s.settle(ctx, round)
	if err != nil {
		return DuelCancelResult{Busy: true}, nil
	}
	res.Cancelled = true
	res.Refunded, res.Total = payout.entries, payout.points
	return res, nil
}

func sumEntries(entries []DuelStake) int64 {
	var total int64
	for _, e := range entries {
		total += e.Stake
	}
	return total
}

func (s *ValkeyDuelStore) escrowedStakes(ctx context.Context, broadcasterID uint64, st *DuelState) ([]DuelStake, error) {
	fallback := []DuelStake{st.openerStake()}
	if st.Kind != DuelPot {
		return fallback, nil
	}
	m, err := pkg_valkey.HashAll(ctx, s.client, duelKey(duelEntriesPrefix, broadcasterID))
	if err != nil {
		return nil, err
	}
	if len(m) == 0 {
		return fallback, nil
	}
	return parseDuelLedger(m), nil
}

func (s *ValkeyDuelStore) Status(ctx context.Context, broadcasterID uint64) (DuelStatus, error) {
	st := DuelStatus{SecondsLeft: -1}
	raw, ok, err := pkg_valkey.ReadString(ctx, s.client, duelKey(duelStatePrefix, broadcasterID))
	if err != nil {
		return st, err
	}
	if !ok {
		return st, nil
	}
	state := DuelState{}
	if codec.UnmarshalFromString(raw, &state) != nil {
		return st, nil
	}
	if state.Result != nil {
		st.Settling = true
		return st, nil
	}
	left, err := pkg_valkey.TTLSeconds(ctx, s.client, duelKey(duelDeadlinePrefix, broadcasterID))
	if err != nil {
		return st, err
	}
	st.Open = left > 0
	st.Kind = state.Kind
	st.Opener = state.Opener
	st.Challenged = state.Challenged
	st.Stake = state.OpenerStake
	st.SecondsLeft = left
	if state.Kind == DuelChallenge {
		st.Entrants = 2
		st.Pot = state.OpenerStake
		return st, nil
	}
	pool, err := s.readLedger(ctx, broadcasterID)
	if err != nil {
		return st, err
	}
	st.Entrants = pool.entrants
	st.Pot = pool.pot
	return st, nil
}

type duelRound struct {
	broadcasterID uint64
	state         *DuelState
	replaces      []string
}

// Store the result before any point moves, or a retry can draw and pay a second winner.
func (s *ValkeyDuelStore) decide(ctx context.Context, round duelRound, receipt DuelReceipt, owed []DuelStake) error {
	receipt.ResolvedAt = time.Now().UnixMilli()
	receipt.SnapKey = fmt.Sprintf("%s%d:%d", duelSnapPrefix, round.broadcasterID, receipt.ResolvedAt)
	round.state.Result, round.state.Owed = &receipt, owed

	decided, err := codec.MarshalToString(round.state)
	if err != nil {
		return err
	}
	replaces := append([]string{decided}, round.replaces...)
	doc := pkg_valkey.CASDocument{Key: duelKey(duelStatePrefix, round.broadcasterID), TTL: duelReceiptTTL}
	return s.persist(ctx, round.broadcasterID, func(ctx context.Context) error {
		return doc.Update(ctx, s.client, func(raw string) (string, error) {
			if !slices.Contains(replaces, raw) {
				return "", errDuelRoundChanged
			}
			return decided, nil
		})
	})
}

func (s *ValkeyDuelStore) decideCancel(ctx context.Context, round duelRound, entries []DuelStake) error {
	return s.decide(ctx, round, DuelReceipt{
		Outcome: DuelCanceled, Stakes: ledgerMap(entries), Pot: sumEntries(entries),
	}, entries)
}

func (s *ValkeyDuelStore) decideUnplayed(ctx context.Context, round duelRound, outcome DuelOutcome) error {
	st := round.state
	return s.decide(ctx, round, DuelReceipt{
		Outcome: outcome, Loser: st.Challenged, RefundTo: st.Opener, Pot: st.OpenerStake,
	}, []DuelStake{st.openerStake()})
}

func (s *ValkeyDuelStore) settle(ctx context.Context, round duelRound) (duelPayout, error) {
	payout, err := s.payOwed(ctx, round)
	if err == nil {
		err = s.teardown(ctx, round)
	}
	if err != nil {
		s.rearm(ctx, round.broadcasterID)
	}
	return payout, err
}

func (s *ValkeyDuelStore) payOwed(ctx context.Context, round duelRound) (duelPayout, error) {
	payout := duelPayout{}
	for _, owed := range round.state.Owed {
		balance, err := s.credit(ctx, round, owed)
		switch {
		case err == nil:
			payout = duelPayout{entries: payout.entries + 1, points: payout.points + owed.Stake, balance: balance}
		case !permanentCreditError(err):
			return payout, err
		}
	}
	return payout, nil
}

func (s *ValkeyDuelStore) credit(ctx context.Context, round duelRound, owed DuelStake) (int64, error) {
	balance, err := s.cfg.Wallet.Credit(ctx, PointCredit{
		BroadcasterID: round.broadcasterID, ViewerID: owed.ViewerID, ViewerLogin: owed.Login, Value: owed.Stake,
		Key:              fmt.Sprintf("duel:%d:%d", round.state.OpenedAt, owed.ViewerID),
		AccountCreatedAt: round.state.Instance,
	})
	if err != nil {
		s.log.Warn("duel: credit failed", module.BIDField(round.broadcasterID), zap.String("login", owed.Login),
			zap.Int64("amount", owed.Stake), zap.Bool("refused", permanentCreditError(err)), zap.Error(err))
	}
	return balance, err
}

func (s *ValkeyDuelStore) teardown(ctx context.Context, round duelRound) error {
	broadcasterID, receipt := round.broadcasterID, round.state.Result
	blob, err := codec.Marshal(receipt)
	if err != nil {
		return err
	}
	spec := pkg_valkey.SnapshotReceiptSpec{
		Escrow:  pkg_valkey.RenameTTL{From: duelKey(duelEntriesPrefix, broadcasterID), To: receipt.SnapKey, TTL: duelReceiptTTL},
		Receipt: pkg_valkey.Key{Name: duelKey(duelLastPrefix, broadcasterID), TTL: duelReceiptTTL}, ReceiptValue: string(blob),
		Drop: []string{duelKey(duelStatePrefix, broadcasterID), duelKey(duelDeadlinePrefix, broadcasterID)},
	}
	err = s.persist(ctx, broadcasterID, func(ctx context.Context) error { return s.closeRound(ctx, round, spec) })
	if err == nil {
		s.recordRound(receipt)
	}
	return err
}

// A lost reply can leave the round closed and the slot reopened, so an unchecked repeat would delete the next duel.
func (s *ValkeyDuelStore) closeRound(ctx context.Context, round duelRound, spec pkg_valkey.SnapshotReceiptSpec) error {
	st, _, err := pkg_valkey.ReadJSON[DuelState](ctx, s.client, duelKey(duelStatePrefix, round.broadcasterID))
	if err != nil || st.OpenedAt != round.state.OpenedAt {
		return err
	}
	return pkg_valkey.SnapshotThenReceipt(ctx, s.client, spec)
}

func (s *ValkeyDuelStore) persist(ctx context.Context, broadcasterID uint64, write func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.closeWindow)
	defer cancel()

	err := write(ctx)
	for err != nil && utils.Sleep(ctx, duelRetryPause) == nil {
		err = write(ctx)
	}
	if err != nil {
		s.log.Warn("duel: write failed, stakes held", module.BIDField(broadcasterID), zap.Error(err))
	}
	return err
}
