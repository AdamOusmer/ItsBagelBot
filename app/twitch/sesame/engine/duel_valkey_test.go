// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"sync"
	"testing"

	"ItsBagelBot/internal/channelruntime"
	"ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const duelAccountInstance = 101

var duelViewerIDs = map[string]uint64{"alice": 1, "bob": 2, "carol": 3, "ghost": 4, "mod": 5}

func p(login string) DuelParty { return DuelParty{ID: duelViewerIDs[login], Login: login} }

func duelAccountName(id uint64) string {
	for name, viewerID := range duelViewerIDs {
		if viewerID == id {
			return name
		}
	}
	return ""
}

// Balances are keyed by account name but looked up by viewer ID, so a stale login in the entry changes nothing.
type fakeWallet struct {
	mu       sync.Mutex
	balances map[string]int64
	debits   map[string]debitAnswer
	credits  map[string]PointCredit
}

type debitAnswer struct {
	debit        PointDebit
	found, spent bool
}

func (w *fakeWallet) Debit(_ context.Context, debit PointDebit) (found, spent bool, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	answer, replayed := w.debits[debit.Key]
	switch {
	case !replayed:
		answer = w.spend(debit)
	case answer.debit != debit:
		return false, false, bus.RPCReplyError{Code: rpc.CodeConflict}
	}
	return answer.found, answer.spent, nil
}

func (w *fakeWallet) spend(debit PointDebit) debitAnswer {
	name := duelAccountName(debit.ViewerID)
	balance, known := w.balances[name]
	answer := debitAnswer{debit: debit, found: known, spent: known && balance >= debit.Value}
	if answer.spent {
		w.balances[name] = balance - debit.Value
	}
	w.debits[debit.Key] = answer
	return answer
}

func (w *fakeWallet) stakesTaken(viewerID uint64) int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	taken := int64(0)
	for _, answer := range w.debits {
		if answer.spent && answer.debit.ViewerID == viewerID {
			taken++
		}
	}
	return taken
}

func (w *fakeWallet) Credit(_ context.Context, credit PointCredit) (int64, error) {
	if credit.ViewerID == 0 {
		return 0, bus.RPCReplyError{Code: rpc.CodeInvalid}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	name := duelAccountName(credit.ViewerID)
	paid, replayed := w.credits[credit.Key]
	switch {
	case !replayed:
		w.credits[credit.Key] = credit
		w.balances[name] += credit.Value
	case paid != credit:
		return 0, bus.RPCReplyError{Code: rpc.CodeConflict}
	}
	return w.balances[name], nil
}

func (w *fakeWallet) snapshot() map[string]int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make(map[string]int64, len(w.balances))
	for login, balance := range w.balances {
		out[login] = balance
	}
	return out
}

func duelStoreFor(t *testing.T, balances map[string]int64) (*ValkeyDuelStore, *fakeWallet, uint64) {
	t.Helper()
	client := newHotPathTestClient(t)
	wallet := &fakeWallet{balances: balances, debits: map[string]debitAnswer{}, credits: map[string]PointCredit{}}
	id := freshChannel()
	t.Cleanup(func() {
		client.Do(context.Background(), client.B().Del().Key(
			duelKey(duelDeadlinePrefix, id), duelKey(duelStatePrefix, id), duelKey(duelEntriesPrefix, id),
			duelKey(duelDrawPrefix, id), duelKey(duelLastPrefix, id),
		).Build())
	})
	announce := AnnouncementConfig{
		Runtime: announcementRuntime{channelruntime.Snapshot{Registered: true, AccountCreatedAt: duelAccountInstance}},
		Proj:    fakeReader{}, Pub: &fakePublisher{},
	}
	return NewValkeyDuelStore(client, DuelConfig{AnnouncementConfig: announce, Wallet: wallet}, nil), wallet, id
}

func TestValkeyDuelOpenValidatesTheSpecAndTheOpenersBalance(t *testing.T) {
	cases := []struct {
		name        string
		spec        DuelOpenSpec
		wantErr     bool
		want        DuelOpenResult
		wantBalance int64
	}{
		{"a stake below the floor is refused", DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 0}, true, DuelOpenResult{}, 500},
		{"a stake above the ceiling is refused", DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: DuelMaxStake + 1}, true, DuelOpenResult{}, 500},
		{"an opener is required", DuelOpenSpec{Kind: DuelPot, Stake: 10}, true, DuelOpenResult{}, 500},
		{"an unknown kind is refused", DuelOpenSpec{Kind: "melee", Opener: p("alice"), Stake: 10}, true, DuelOpenResult{}, 500},
		{"a challenge needs a challenged party", DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Stake: 10}, true, DuelOpenResult{}, 500},
		{"a self-challenge is refused", DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("alice"), Stake: 10}, true, DuelOpenResult{}, 500},
		{"an opener who cannot cover the stake is short", DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 501}, false, DuelOpenResult{Short: true}, 500},
		{"an opener loyalty has never seen is unknown", DuelOpenSpec{Kind: DuelPot, Opener: p("ghost"), Stake: 10}, false, DuelOpenResult{Unknown: true}, 500},
		{"a valid pot escrows the opener's stake", DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100}, false, DuelOpenResult{Started: true}, 400},
		{"a valid challenge escrows the opener's stake", DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 100}, false, DuelOpenResult{Started: true}, 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 500})

			res, err := store.Open(context.Background(), id, tc.spec)

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.want, res)
			assert.Equal(t, tc.wantBalance, wallet.snapshot()["alice"])
		})
	}
}

func TestValkeyDuelPotJoinsEscrowEachStakeOnce(t *testing.T) {
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 100, "carol": 5})
	ctx := context.Background()
	opened, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100})
	require.NoError(t, err)
	require.True(t, opened.Started)
	joins := []struct {
		name   string
		login  string
		stake  int64
		want   DuelJoinResult
		wantOK bool
	}{
		{"a funded viewer joins", "bob", 20, DuelJoinResult{Open: true, Joined: true, Pot: 120, Entrants: 2}, true},
		{"a repeat join does not debit again", "bob", 20, DuelJoinResult{Open: true, Already: true, Pot: 120, Entrants: 2}, true},
		{"a viewer who cannot cover the stake is short", "carol", 30, DuelJoinResult{Open: true, Short: true, Pot: 120, Entrants: 2}, true},
		{"a viewer loyalty has never seen is unknown", "ghost", 30, DuelJoinResult{Open: true, Unknown: true, Pot: 120, Entrants: 2}, true},
		{"a zero stake is refused", "bob", 0, DuelJoinResult{}, false},
		{"a stake above the ceiling is refused", "bob", DuelMaxStake + 1, DuelJoinResult{}, false},
	}
	for _, step := range joins {
		got, err := store.Join(ctx, id, p(step.login), step.stake)

		assert.Equal(t, step.wantOK, err == nil, step.name)
		assert.Equal(t, step.want, got, step.name)
	}

	status, err := store.Status(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, DuelPot, status.Kind)
	assert.EqualValues(t, 120, status.Pot)
	assert.EqualValues(t, 2, status.Entrants)
	assert.Equal(t, map[string]int64{"alice": 400, "bob": 80, "carol": 5}, wallet.snapshot(), "each stake left its wallet exactly once")
}

func TestValkeyDuelCancelRefundsOnlyTheValidLedgerEntries(t *testing.T) {
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 100})
	ctx := context.Background()
	_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100})
	require.NoError(t, err)
	_, err = store.Join(ctx, id, p("bob"), 20)
	require.NoError(t, err)
	client := newHotPathTestClient(t)
	require.NoError(t, client.Do(ctx, client.B().Hset().Key(duelKey(duelEntriesPrefix, id)).
		FieldValue().FieldValue("ghost", "0").FieldValue("junk", "points").Build()).Error())

	stranger, err := store.Cancel(ctx, id, p("bob"), false)
	require.NoError(t, err)
	cancelled, err := store.Cancel(ctx, id, p("mod"), true)
	require.NoError(t, err)

	assert.Equal(t, DuelCancelResult{Found: true}, stranger, "only the opener or a moderator may cancel")
	assert.Equal(t, DuelCancelResult{Found: true, Cancelled: true, Refunded: 2, Total: 120}, cancelled)
	assert.Equal(t, map[string]int64{"alice": 500, "bob": 100}, wallet.snapshot(), "every valid stake came back, junk entries paid nothing")
}

func duelRoundWithout(t *testing.T, round DuelOpenSpec, lost ...string) (*ValkeyDuelStore, *fakeWallet, uint64) {
	t.Helper()
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 100, "carol": 50})
	ctx := context.Background()
	_, err := store.Open(ctx, id, round)
	require.NoError(t, err)
	_, err = store.Join(ctx, id, p("bob"), 20)
	require.NoError(t, err)
	client := newHotPathTestClient(t)
	for _, prefix := range lost {
		require.NoError(t, client.Do(ctx, client.B().Del().Key(duelKey(prefix, id)).Build()).Error())
	}
	return store, wallet, id
}

func TestValkeyDuelOpenWaitsForTheRoundThatHoldsStakes(t *testing.T) {
	cases := []struct {
		name  string
		round DuelOpenSpec
		want  DuelCancelResult
	}{
		{"an undrawn pot keeps every stake", DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100},
			DuelCancelResult{Found: true, Cancelled: true, Refunded: 2, Total: 120}},
		{"an unanswered challenge keeps the opener's stake", DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 100},
			DuelCancelResult{Found: true, Cancelled: true, Refunded: 1, Total: 100}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, wallet, id := duelRoundWithout(t, tc.round, duelDeadlinePrefix)
			ctx := context.Background()

			second, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelChallenge, Opener: p("carol"), Challenged: p("bob"), Stake: 1})
			require.NoError(t, err)
			assert.Equal(t, DuelOpenResult{Busy: true}, second)

			status, err := store.Status(ctx, id)
			require.NoError(t, err)
			assert.True(t, status.Open, "the round has a deadline again")
			assert.Equal(t, tc.want.Total, status.Pot)

			cancelled, err := store.Cancel(ctx, id, p("mod"), true)
			require.NoError(t, err)
			assert.Equal(t, tc.want, cancelled)
			assert.Equal(t, map[string]int64{"alice": 500, "bob": 100, "carol": 50}, wallet.snapshot(), "every stake came back")
		})
	}
}

func TestValkeyDuelJoinedPotAlwaysHasADeadline(t *testing.T) {
	cases := []struct {
		name        string
		lost        []string
		wantSeconds int64
	}{
		{"a running pot keeps its own deadline", nil, 300},
		{"a pot without a deadline gets the default one", []string{duelDeadlinePrefix}, DuelDefaultPotSeconds},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pot := DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100, PotSeconds: 300}
			store, _, id := duelRoundWithout(t, pot, tc.lost...)
			ctx := context.Background()

			joined, err := store.Join(ctx, id, p("carol"), 30)
			require.NoError(t, err)
			assert.Equal(t, DuelJoinResult{Open: true, Joined: true, Pot: 150, Entrants: 3}, joined)

			status, err := store.Status(ctx, id)
			require.NoError(t, err)
			assert.True(t, status.Open)
			assert.InDelta(t, tc.wantSeconds, status.SecondsLeft, 10)
		})
	}
}

func TestValkeyDuelOpenReturnsTheStakesOfAnEarlierRound(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		next   DuelOpenSpec
		finish func(*ValkeyDuelStore, uint64) error
	}{
		{"before a challenge that is declined", DuelOpenSpec{Kind: DuelChallenge, Opener: p("carol"), Challenged: p("bob"), Stake: 1},
			func(store *ValkeyDuelStore, id uint64) error {
				_, err := store.Decline(ctx, id, p("bob"))
				return err
			}},
		{"before a pot that is cancelled", DuelOpenSpec{Kind: DuelPot, Opener: p("carol"), Stake: 1},
			func(store *ValkeyDuelStore, id uint64) error {
				_, err := store.Cancel(ctx, id, p("mod"), true)
				return err
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			earlier := DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100}
			store, wallet, id := duelRoundWithout(t, earlier, duelStatePrefix, duelDeadlinePrefix)

			opened, err := store.Open(ctx, id, tc.next)
			require.NoError(t, err)
			assert.Equal(t, DuelOpenResult{Started: true}, opened)
			assert.Equal(t, map[string]int64{"alice": 500, "bob": 100, "carol": 49}, wallet.snapshot(), "only the new stake is held")

			status, err := store.Status(ctx, id)
			require.NoError(t, err)
			assert.EqualValues(t, 1, status.Pot, "the new round starts from its own stake")

			require.NoError(t, tc.finish(store, id))
			assert.Equal(t, map[string]int64{"alice": 500, "bob": 100, "carol": 50}, wallet.snapshot(), "every stake came back")

			client := newHotPathTestClient(t)
			entries, err := client.Do(ctx, client.B().Hlen().Key(duelKey(duelEntriesPrefix, id)).Build()).AsInt64()
			require.NoError(t, err)
			assert.Zero(t, entries, "the ledger holds nothing from the earlier round")
		})
	}
}

func TestValkeyDuelOpenStartsOnlyOnceTheLedgerIsReadable(t *testing.T) {
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 100})
	ctx := context.Background()
	client := newHotPathTestClient(t)
	ledgerKey := duelKey(duelEntriesPrefix, id)
	require.NoError(t, client.Do(ctx, client.B().Set().Key(ledgerKey).Value("not a ledger").Build()).Error())
	spec := DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 50}

	refused, err := store.Open(ctx, id, spec)
	require.Error(t, err)
	assert.Equal(t, DuelOpenResult{}, refused)
	assert.Equal(t, map[string]int64{"alice": 500, "bob": 100}, wallet.snapshot(), "no stake was taken")

	require.NoError(t, client.Do(ctx, client.B().Del().Key(ledgerKey).Build()).Error())
	opened, err := store.Open(ctx, id, spec)
	require.NoError(t, err)
	assert.Equal(t, DuelOpenResult{Started: true}, opened)
}

func TestValkeyDuelChallengeSettlement(t *testing.T) {
	cases := []struct {
		name       string
		openerWins bool
		want       map[string]int64
	}{
		{"the opener wins the coin flip and takes the pot", true, map[string]int64{"alice": 150, "bob": 50}},
		{"the challenged wins the coin flip and takes the pot", false, map[string]int64{"alice": 50, "bob": 150}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			flip := FlipDuelCoin
			FlipDuelCoin = func() bool { return tc.openerWins }
			t.Cleanup(func() { FlipDuelCoin = flip })
			store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 100, "bob": 100, "carol": 100})
			ctx := context.Background()
			_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 50})
			require.NoError(t, err)

			stranger, err := store.Accept(ctx, id, p("carol"))
			require.NoError(t, err)
			accepted, err := store.Accept(ctx, id, DuelParty{ID: duelViewerIDs["bob"], Login: "bob_renamed"})
			require.NoError(t, err)

			assert.Equal(t, DuelAcceptResult{Found: true, WrongUser: true}, stranger, "only the challenged party may accept")
			assert.Equal(t, [3]int64{100, 50, 150}, [3]int64{accepted.Pot, accepted.Stake, accepted.Balance})
			wantBalances := map[string]int64{"alice": tc.want["alice"], "bob": tc.want["bob"], "carol": 100}
			assert.Equal(t, wantBalances, wallet.snapshot())
		})
	}
}

func TestValkeyDuelChallengeRefusals(t *testing.T) {
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 100, "bob": 10})
	ctx := context.Background()
	_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 50})
	require.NoError(t, err)

	short, err := store.Accept(ctx, id, p("bob"))
	require.NoError(t, err)
	wrong, err := store.Decline(ctx, id, p("carol"))
	require.NoError(t, err)
	declined, err := store.Decline(ctx, id, p("bob"))
	require.NoError(t, err)

	assert.Equal(t, DuelAcceptResult{Found: true, Short: true}, short, "a challenged party who cannot cover the stake leaves the duel open")
	assert.Equal(t, DuelDeclineResult{Found: true, WrongUser: true}, wrong)
	assert.Equal(t, DuelDeclineResult{Found: true, Declined: true, Opener: "alice", Refund: 50}, declined)
	assert.Equal(t, map[string]int64{"alice": 100, "bob": 10}, wallet.snapshot(), "a declined challenge refunds the opener in full")
}
