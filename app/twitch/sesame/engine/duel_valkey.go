// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"fmt"
	"strconv"
	"strings"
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

	// Must stay well under duelDrawLockTTL, or a second resolver can pay the same round.
	duelCloseWindow = 4 * time.Second
	duelRetryPause  = 100 * time.Millisecond
)

type DuelKind string

const (
	DuelPot       DuelKind = "pot"
	DuelChallenge DuelKind = "challenge"
)

type DuelState struct {
	Kind        DuelKind `json:"kind"`
	Opener      string   `json:"opener"`
	OpenerID    uint64   `json:"opener_id,omitempty"`
	OpenerStake int64    `json:"opener_stake"`
	Challenged  string   `json:"challenged,omitempty"`
	ChallengeID uint64   `json:"challenged_id,omitempty"`
	OpenedAt    int64    `json:"opened_at"`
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
	Debit(ctx context.Context, broadcasterID uint64, entry DuelStake) (found, spent bool, err error)
	Credit(ctx context.Context, broadcasterID uint64, entry DuelStake) (balance int64, err error)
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
	won, err := pkg_valkey.NewOwnerLock(s.client, duelKey(duelDeadlinePrefix, broadcasterID), string(spec.Kind)).
		Acquire(ctx, time.Duration(seconds)*time.Second)
	if err != nil {
		return res, err
	}
	if !won {
		res.Busy = true
		return res, nil
	}
	return s.install(ctx, broadcasterID, spec)
}

func (s *ValkeyDuelStore) install(ctx context.Context, broadcasterID uint64, spec DuelOpenSpec) (DuelOpenResult, error) {
	res := DuelOpenResult{}
	state := DuelState{
		Kind: spec.Kind, Opener: spec.Opener.Login, OpenerID: spec.Opener.ID, OpenerStake: spec.Stake,
		Challenged: spec.Challenged.Login, ChallengeID: spec.Challenged.ID, OpenedAt: time.Now().UnixMilli(),
	}

	found, spent, err := s.cfg.Wallet.Debit(ctx, broadcasterID, spec.Opener.stake(spec.Stake))
	switch {
	case err != nil:
		s.releaseSlot(ctx, broadcasterID)
		return res, err
	case !found:
		s.releaseSlot(ctx, broadcasterID)
		res.Unknown = true
		return res, nil
	case !spent:
		s.releaseSlot(ctx, broadcasterID)
		res.Short = true
		return res, nil
	}

	blob, err := codec.Marshal(state)
	if err == nil {
		err = s.writeInstall(ctx, broadcasterID, spec, blob)
	}
	if err != nil {
		s.compensateOpen(ctx, broadcasterID, state)
		return res, err
	}
	res.Started = true
	return res, nil
}

func (s *ValkeyDuelStore) writeInstall(ctx context.Context, broadcasterID uint64, spec DuelOpenSpec, blob []byte) error {
	var escrow *pkg_valkey.HashFieldTTL
	if spec.Kind == DuelPot {
		entry := spec.Opener.stake(spec.Stake)
		escrow = &pkg_valkey.HashFieldTTL{
			Key: duelKey(duelEntriesPrefix, broadcasterID), Field: entry.ledgerField(), Value: entry.ledgerValue(),
			TTL: duelStateTTL,
		}
	}
	return pkg_valkey.InstallWithEscrowField(ctx, s.client, pkg_valkey.InstallSpec{
		State:      pkg_valkey.Key{Name: duelKey(duelStatePrefix, broadcasterID), TTL: duelStateTTL},
		StateValue: string(blob), Escrow: escrow,
	})
}

func (s *ValkeyDuelStore) compensateOpen(ctx context.Context, broadcasterID uint64, state DuelState) {
	if _, err := s.cfg.Wallet.Credit(ctx, broadcasterID, state.openerStake()); err != nil {
		s.log.Warn("duel: open rollback refund failed", module.BIDField(broadcasterID),
			zap.String("login", state.Opener), zap.Int64("amount", state.OpenerStake), zap.Error(err))
	}
	s.releaseSlot(ctx, broadcasterID)
	_ = pkg_valkey.DelKeys(ctx, s.client, duelKey(duelEntriesPrefix, broadcasterID), duelKey(duelStatePrefix, broadcasterID))
}

func (s *ValkeyDuelStore) releaseSlot(ctx context.Context, broadcasterID uint64) {
	_ = pkg_valkey.DelKeys(ctx, s.client, duelKey(duelDeadlinePrefix, broadcasterID))
}

func (s *ValkeyDuelStore) Join(ctx context.Context, broadcasterID uint64, who DuelParty, stake int64) (DuelJoinResult, error) {
	res := DuelJoinResult{}
	if stake <= 0 || stake > DuelMaxStake {
		return res, fmt.Errorf("duel: join stake invalid (%d)", stake)
	}

	st, lock, busy := s.beginResolution(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
	if st == nil {
		return res, nil
	}
	res.Open = true
	if st.Kind != DuelPot {
		res.ChallengePending = true
		return res, nil
	}
	return s.joinPot(ctx, broadcasterID, who.stake(stake), res)
}

// Claim the seat before debiting so a duplicate join never moves points twice.
func (s *ValkeyDuelStore) joinPot(ctx context.Context, broadcasterID uint64, entry DuelStake, res DuelJoinResult) (DuelJoinResult, error) {
	added, err := s.claimSeat(ctx, broadcasterID, entry)
	if err != nil {
		return res, err
	}
	if !added {
		res.Already = true
		return s.joinTotals(ctx, broadcasterID, res)
	}

	found, spent, err := s.cfg.Wallet.Debit(ctx, broadcasterID, entry)
	switch {
	case err != nil:
		s.unclaimSeat(ctx, broadcasterID, entry)
		return res, err
	case !found:
		s.unclaimSeat(ctx, broadcasterID, entry)
		res.Unknown = true
		return s.joinTotals(ctx, broadcasterID, res)
	case !spent:
		s.unclaimSeat(ctx, broadcasterID, entry)
		res.Short = true
		return s.joinTotals(ctx, broadcasterID, res)
	}

	_ = pkg_valkey.Expire(ctx, s.client, duelKey(duelStatePrefix, broadcasterID), duelStateTTL)

	res.Joined = true
	return s.joinTotals(ctx, broadcasterID, res)
}

func (s *ValkeyDuelStore) claimSeat(ctx context.Context, broadcasterID uint64, entry DuelStake) (bool, error) {
	field := pkg_valkey.HashField{Key: duelKey(duelEntriesPrefix, broadcasterID), Field: entry.ledgerField()}
	return pkg_valkey.HSetIfAbsent(ctx, s.client, field, entry.ledgerValue())
}

func (s *ValkeyDuelStore) unclaimSeat(ctx context.Context, broadcasterID uint64, entry DuelStake) {
	if err := (pkg_valkey.HashField{Key: duelKey(duelEntriesPrefix, broadcasterID), Field: entry.ledgerField()}).Delete(ctx, s.client); err != nil {
		s.log.Warn("duel: join rollback unclaim failed", module.BIDField(broadcasterID),
			zap.String("login", entry.Login), zap.Error(err))
	}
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
	vals, err := pkg_valkey.HValues(ctx, s.client, duelKey(duelEntriesPrefix, broadcasterID))
	if err != nil {
		return poolSummary{}, err
	}
	return poolSummary{entrants: int64(len(vals)), pot: sumStakes(vals)}, nil
}

func (s *ValkeyDuelStore) stateOf(ctx context.Context, broadcasterID uint64) *DuelState {
	st, ok, err := pkg_valkey.ReadJSON[DuelState](ctx, s.client, duelKey(duelStatePrefix, broadcasterID))
	if err != nil {
		s.log.Warn("duel: state read failed", module.BIDField(broadcasterID), zap.Error(err))
	}
	if !ok {
		return nil
	}
	return &st
}

func (s *ValkeyDuelStore) beginResolution(ctx context.Context, broadcasterID uint64) (*DuelState, pkg_valkey.OwnerLock, bool) {
	lock, held := s.holdSection(ctx, broadcasterID)
	if !held {
		return nil, lock, true
	}
	return s.stateOf(ctx, broadcasterID), lock, false
}

func (s *ValkeyDuelStore) Accept(ctx context.Context, broadcasterID uint64, who DuelParty) (DuelAcceptResult, error) {
	res := DuelAcceptResult{}
	st, lock, busy := s.beginResolution(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
	if st == nil {
		return res, nil
	}
	res.Found = true
	if !challengeAddressed(st, who) {
		res.WrongUser = true
		return res, nil
	}

	found, spent, err := s.cfg.Wallet.Debit(ctx, broadcasterID, who.stake(st.OpenerStake))
	switch {
	case err != nil:
		return res, err
	case !found:
		res.Unknown = true
		return res, nil
	case !spent:
		res.Short = true
		return res, nil
	}

	receipt, winner := flipChallenge(st)
	if err := s.teardown(ctx, duelRound{broadcasterID, st.OpenedAt}, &receipt, true); err != nil {
		s.refund(ctx, broadcasterID, who.stake(st.OpenerStake))
		return res, err
	}
	balance, payErr := s.payWinner(ctx, broadcasterID, winner)
	res.Unpaid = payErr != nil
	res.Accepted = true
	res.Winner, res.Loser, res.Pot, res.Stake = receipt.Winner, receipt.Loser, receipt.Pot, st.OpenerStake
	res.Balance = balance
	return res, nil
}

func flipChallenge(st *DuelState) (DuelReceipt, DuelStake) {
	winner, loser, pot := st.challengedParty(), st.openerParty(), st.OpenerStake*2
	if FlipDuelCoin() {
		winner, loser = loser, winner
	}
	return DuelReceipt{
		Outcome: DuelWon, Winner: winner.Login, Loser: loser.Login, Pot: pot,
		ResolvedAt: time.Now().UnixMilli(),
	}, winner.stake(pot)
}

func (s *ValkeyDuelStore) payWinner(ctx context.Context, broadcasterID uint64, entry DuelStake) (int64, error) {
	balance, err := s.cfg.Wallet.Credit(ctx, broadcasterID, entry)
	if err != nil {
		s.log.Warn("duel: winner credit failed", module.BIDField(broadcasterID),
			zap.String("winner", entry.Login), zap.Int64("pot", entry.Stake), zap.Error(err))
	}
	return balance, err
}

func challengeAddressed(st *DuelState, who DuelParty) bool {
	return st.Kind == DuelChallenge && st.challengedParty().is(who)
}

func (s *ValkeyDuelStore) Decline(ctx context.Context, broadcasterID uint64, who DuelParty) (DuelDeclineResult, error) {
	res := DuelDeclineResult{}
	st, lock, busy := s.beginResolution(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
	if st == nil {
		return res, nil
	}
	res.Found = true
	if !challengeAddressed(st, who) {
		res.WrongUser = true
		return res, nil
	}

	refund := st.OpenerStake
	receipt := DuelReceipt{
		Outcome: DuelDeclined, Loser: st.Challenged, RefundTo: st.Opener, Pot: refund,
		ResolvedAt: time.Now().UnixMilli(),
	}
	if err := s.teardown(ctx, duelRound{broadcasterID, st.OpenedAt}, &receipt, false); err != nil {
		return res, err
	}
	s.refund(ctx, broadcasterID, st.openerStake())

	res.Declined = true
	res.Opener = st.Opener
	res.Refund = refund
	return res, nil
}

func (s *ValkeyDuelStore) Cancel(ctx context.Context, broadcasterID uint64, who DuelParty, moderator bool) (DuelCancelResult, error) {
	res := DuelCancelResult{}
	st, lock, busy := s.beginResolution(ctx, broadcasterID)
	if busy {
		res.Busy = true
		return res, nil
	}
	defer lock.Release(ctx)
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

	total := sumEntries(entries)
	// Receipt and teardown before paying, so a second cancel finds nothing to double-refund.
	receipt := DuelReceipt{
		Outcome: DuelCanceled, Stakes: ledgerMap(entries), Pot: total,
		ResolvedAt: time.Now().UnixMilli(),
	}
	if err := s.teardown(ctx, duelRound{broadcasterID, st.OpenedAt}, &receipt, len(entries) > 0); err != nil {
		return res, err
	}
	res.Refunded = s.refundAll(ctx, broadcasterID, entries)
	res.Cancelled = true
	res.Total = total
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

func (s *ValkeyDuelStore) refundAll(ctx context.Context, broadcasterID uint64, entries []DuelStake) (refunded int64) {
	for _, entry := range entries {
		if _, err := s.cfg.Wallet.Credit(ctx, broadcasterID, entry); err != nil {
			s.log.Warn("duel: cancel refund failed", module.BIDField(broadcasterID),
				zap.String("login", entry.Login), zap.Int64("amount", entry.Stake), zap.Error(err))
			continue
		}
		refunded++
	}
	return refunded
}

func (s *ValkeyDuelStore) refund(ctx context.Context, broadcasterID uint64, entry DuelStake) {
	if _, err := s.cfg.Wallet.Credit(ctx, broadcasterID, entry); err != nil {
		s.log.Warn("duel: refund failed", module.BIDField(broadcasterID),
			zap.String("login", entry.Login), zap.Int64("amount", entry.Stake), zap.Error(err))
	}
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

func (s *ValkeyDuelStore) teardown(ctx context.Context, round duelRound, receipt *DuelReceipt, hasLedger bool) error {
	broadcasterID := round.broadcasterID
	now := receipt.ResolvedAt
	lastKey := duelKey(duelLastPrefix, broadcasterID)

	blob, err := codec.Marshal(receipt)
	if err != nil {
		s.log.Warn("duel: receipt marshal failed", zap.Error(err))
	}
	var escrow *pkg_valkey.RenameTTL
	if receipt.SnapKey == "" && hasLedger {
		snap := duelSnapPrefix + strconv.FormatUint(broadcasterID, 10) + ":" + strconv.FormatInt(now, 10)
		escrow = &pkg_valkey.RenameTTL{From: duelKey(duelEntriesPrefix, broadcasterID), To: snap, TTL: duelReceiptTTL}
	}
	drop := []string{duelKey(duelStatePrefix, broadcasterID), duelKey(duelDeadlinePrefix, broadcasterID)}
	spec := pkg_valkey.CloseSpec{
		Receipt: pkg_valkey.Key{Name: lastKey, TTL: duelReceiptTTL}, ReceiptValue: string(blob), Drop: drop, Escrow: escrow,
	}
	return s.closeRound(ctx, round, receipt, func(ctx context.Context) error {
		return pkg_valkey.CloseWithReceipt(ctx, s.client, spec)
	})
}

type duelRound struct {
	broadcasterID uint64
	openedAt      int64
}

// Paying after a failed close pays twice, and giving up on a lost reply pays nobody.
func (s *ValkeyDuelStore) closeRound(ctx context.Context, round duelRound, receipt *DuelReceipt, run func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, s.closeWindow)
	defer cancel()

	err := run(ctx)
	for err != nil && utils.Sleep(ctx, duelRetryPause) == nil {
		err = s.repeatClose(ctx, round, run)
	}
	if err != nil {
		s.log.Warn("duel: close failed, stakes held", module.BIDField(round.broadcasterID), zap.Error(err))
		return err
	}
	s.recordRound(receipt)
	return nil
}

// A lost reply can leave the round closed and the slot reopened, so an unchecked repeat would delete the next duel.
func (s *ValkeyDuelStore) repeatClose(ctx context.Context, round duelRound, run func(context.Context) error) error {
	st, found, err := pkg_valkey.ReadJSON[DuelState](ctx, s.client, duelKey(duelStatePrefix, round.broadcasterID))
	if err != nil {
		return err
	}
	if !found || st.OpenedAt != round.openedAt {
		return nil
	}
	return run(ctx)
}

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
	dctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	lock, held := s.holdSection(dctx, broadcasterID)
	if !held {
		s.rearm(dctx, broadcasterID)
		return
	}
	defer lock.Release(dctx)

	st := s.stateOf(dctx, broadcasterID)
	if st == nil {
		return
	}
	resolve := s.autoDraw
	if st.Kind == DuelChallenge {
		resolve = s.autoNoShow
	}
	if resolve(dctx, broadcasterID, st) != nil {
		s.rearm(dctx, broadcasterID)
	}
}

// A duel left without a deadline never resolves, so the marker is retried until the caller's context ends.
func (s *ValkeyDuelStore) rearm(ctx context.Context, broadcasterID uint64) {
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

func (s *ValkeyDuelStore) autoDraw(ctx context.Context, broadcasterID uint64, st *DuelState) error {
	m, err := pkg_valkey.HashAll(ctx, s.client, duelKey(duelEntriesPrefix, broadcasterID))
	if err != nil {
		s.log.Warn("duel: auto-draw ledger read failed", module.BIDField(broadcasterID), zap.Error(err))
		return err
	}
	sorted := parseDuelLedger(m)
	if len(sorted) == 0 {
		return s.refundOnly(ctx, broadcasterID, st, DuelCanceled)
	}
	total := int64(0)
	for _, e := range sorted {
		total += e.Stake
	}
	payout := PickDuelStake(sorted, RollDuel(total))
	winner := payout.Login

	snap := duelSnapPrefix + strconv.FormatUint(broadcasterID, 10) + ":" + strconv.FormatInt(time.Now().UnixMilli(), 10)
	receipt := DuelReceipt{
		Outcome: DuelWon, Winner: winner, Pot: total,
		Stakes: ledgerMap(sorted),
		Digest: DigestDuelPool(sorted), SnapKey: snap,
		ResolvedAt: time.Now().UnixMilli(),
	}
	if err := s.teardownWithSnapshot(ctx, duelRound{broadcasterID, st.OpenedAt}, &receipt); err != nil {
		return err
	}

	payout.Stake = total
	balance, err := s.payWinner(ctx, broadcasterID, payout)
	balanceToken := ""
	if err == nil {
		balanceToken = strconv.FormatInt(balance, 10)
	}
	s.announce(ctx, broadcasterID, func(v duelVoice) string { return duelAutoWonText(v, payout, balanceToken) })
	return nil
}

func (s *ValkeyDuelStore) autoNoShow(ctx context.Context, broadcasterID uint64, st *DuelState) error {
	receipt := DuelReceipt{
		Outcome: DuelNoShow, Loser: st.Challenged, RefundTo: st.Opener, Pot: st.OpenerStake,
		ResolvedAt: time.Now().UnixMilli(),
	}
	if err := s.teardown(ctx, duelRound{broadcasterID, st.OpenedAt}, &receipt, false); err != nil {
		return err
	}
	s.refund(ctx, broadcasterID, st.openerStake())
	s.announce(ctx, broadcasterID, func(v duelVoice) string { return duelNoShowText(v, st) })
	return nil
}

func (s *ValkeyDuelStore) refundOnly(ctx context.Context, broadcasterID uint64, st *DuelState, outcome DuelOutcome) error {
	receipt := DuelReceipt{Outcome: outcome, RefundTo: st.Opener, Pot: st.OpenerStake, ResolvedAt: time.Now().UnixMilli()}
	if err := s.teardown(ctx, duelRound{broadcasterID, st.OpenedAt}, &receipt, false); err != nil {
		return err
	}
	s.refund(ctx, broadcasterID, st.openerStake())
	return nil
}

func (s *ValkeyDuelStore) teardownWithSnapshot(ctx context.Context, round duelRound, receipt *DuelReceipt) error {
	broadcasterID := round.broadcasterID
	blob, err := codec.Marshal(receipt)
	if err != nil {
		s.log.Warn("duel: receipt marshal failed", zap.Error(err))
	}
	escrow := pkg_valkey.RenameTTL{From: duelKey(duelEntriesPrefix, broadcasterID), To: receipt.SnapKey, TTL: duelReceiptTTL}
	drop := []string{duelKey(duelStatePrefix, broadcasterID), duelKey(duelDeadlinePrefix, broadcasterID)}
	lastKey := pkg_valkey.Key{Name: duelKey(duelLastPrefix, broadcasterID), TTL: duelReceiptTTL}
	spec := pkg_valkey.SnapshotReceiptSpec{Escrow: escrow, Receipt: lastKey, ReceiptValue: string(blob), Drop: drop}
	return s.closeRound(ctx, round, receipt, func(ctx context.Context) error {
		return pkg_valkey.SnapshotThenReceipt(ctx, s.client, spec)
	})
}
