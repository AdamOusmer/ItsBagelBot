// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"fmt"
	"testing"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	pkg_valkey "ItsBagelBot/pkg/valkey"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLedgerValue(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		stake   int64
		id      uint64
		wantErr bool
	}{
		{"100:42", 100, 42, false},
		{"100", 100, 0, false},
		{"100:x", 100, 0, true},
		{"junk:42", 0, 0, true},
	} {
		stake, id, err := parseLedgerValue(tc.raw)
		assert.Equal(t, tc.wantErr, err != nil, tc.raw)
		assert.Equal(t, tc.stake, stake, tc.raw)
		assert.Equal(t, tc.id, id, tc.raw)
	}
}

type recordingLoyalty struct {
	LoyaltyStore
	debits  []PointDebit
	credits []PointCredit
}

func (r *recordingLoyalty) BalanceDebit(_ context.Context, debit PointDebit) (DebitOutcome, error) {
	r.debits = append(r.debits, debit)
	return DebitOutcome{Balance: loyaltyrpc.Balance{ViewerID: fmtID(debit.ViewerID)}, Spent: true}, nil
}

func (r *recordingLoyalty) BalanceCredit(_ context.Context, credit PointCredit) (CreditOutcome, error) {
	r.credits = append(r.credits, credit)
	return CreditOutcome{Balance: loyaltyrpc.Balance{Points: 110}}, nil
}

func TestLoyaltyWalletActsOnViewerID(t *testing.T) {
	store := &recordingLoyalty{}
	wallet := NewLoyaltyWallet(store)
	debit := PointDebit{BroadcasterID: 2, ViewerID: 42, ViewerLogin: "newname", Value: 10, Key: "duel:stake:m1", AccountCreatedAt: 9}

	found, spent, err := wallet.Debit(t.Context(), debit)
	require.NoError(t, err)
	require.True(t, found && spent)
	credit := PointCredit{BroadcasterID: 2, ViewerID: 42, ViewerLogin: "newname", Value: 10, Key: "duel:7:42", AccountCreatedAt: 9}
	balance, err := wallet.Credit(t.Context(), credit)
	require.NoError(t, err)

	assert.EqualValues(t, 110, balance)
	assert.Equal(t, []PointDebit{debit}, store.debits)
	assert.Equal(t, []PointCredit{credit}, store.credits)
}

func TestValkeyDuelPaymentsNameTheRoundAndTheAccount(t *testing.T) {
	ctx := t.Context()
	cases := []struct {
		name string
		open func(*ValkeyDuelStore, uint64) error
	}{
		{"a round this release opened", func(store *ValkeyDuelStore, id uint64) error {
			_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 50})
			return err
		}},
		{"a round the earlier release opened", func(store *ValkeyDuelStore, id uint64) error {
			raw := `{"kind":"challenge","opener":"alice","opener_id":1,"opener_stake":50,"challenged":"bob","challenged_id":2,"opened_at":1700000000000}`
			return store.client.Do(ctx, store.client.B().Set().Key(duelKey(duelStatePrefix, id)).Value(raw).Build()).Error()
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, _, id := duelStoreFor(t, nil)
			loyalty := &recordingLoyalty{}
			store.cfg.Wallet = NewLoyaltyWallet(loyalty)
			require.NoError(t, tc.open(store, id))
			round, _, err := pkg_valkey.ReadJSON[DuelState](ctx, store.client, duelKey(duelStatePrefix, id))
			require.NoError(t, err)

			_, err = store.Decline(ctx, id, p("bob"))
			require.NoError(t, err)

			assert.Equal(t, []PointCredit{{
				BroadcasterID: id, ViewerID: 1, ViewerLogin: "alice", Value: 50,
				Key: fmt.Sprintf("duel:%d:1", round.OpenedAt), AccountCreatedAt: duelAccountInstance,
			}}, loyalty.credits)
		})
	}
}

func TestValkeyDuelRefundsALedgerEntryByItsViewerID(t *testing.T) {
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 100})
	ctx := t.Context()
	_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100})
	require.NoError(t, err)
	renamed := DuelParty{ID: duelViewerIDs["bob"], Login: "bob_renamed"}
	joined, err := store.Join(ctx, id, renamed, 20)
	require.NoError(t, err)
	require.True(t, joined.Joined)

	cancelled, err := store.Cancel(ctx, id, p("alice"), false)
	require.NoError(t, err)

	assert.True(t, cancelled.Cancelled)
	assert.Equal(t, map[string]int64{"alice": 500, "bob": 100}, wallet.snapshot())
}

func TestValkeyDuelRenameMidDuelCannotJoinTwice(t *testing.T) {
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 100})
	ctx := t.Context()
	_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100})
	require.NoError(t, err)
	first, err := store.Join(ctx, id, p("bob"), 20)
	require.NoError(t, err)
	require.True(t, first.Joined)

	renamed, err := store.Join(ctx, id, DuelParty{ID: duelViewerIDs["bob"], Login: "bob_renamed"}, 20)
	require.NoError(t, err)

	assert.Equal(t, DuelJoinResult{Open: true, Already: true, Pot: 120, Entrants: 2}, renamed)
	assert.Equal(t, map[string]int64{"alice": 400, "bob": 80}, wallet.snapshot())
}

func duelPotWithLegacySeats(t *testing.T) (*ValkeyDuelStore, *fakeWallet, uint64) {
	t.Helper()
	store, wallet, id := duelStoreFor(t, map[string]int64{"alice": 500, "bob": 100})
	ctx := t.Context()
	_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelPot, Opener: p("alice"), Stake: 100})
	require.NoError(t, err)
	client := newHotPathTestClient(t)
	require.NoError(t, client.Do(ctx, client.B().Hset().Key(duelKey(duelEntriesPrefix, id)).
		FieldValue().FieldValue("bob", "20:2").FieldValue("carol", "1000000").Build()).Error())
	return store, wallet, id
}

func TestValkeyDuelLegacyLedgerEntriesStillRefund(t *testing.T) {
	store, wallet, id := duelPotWithLegacySeats(t)
	ctx := t.Context()

	status, err := store.Status(ctx, id)
	require.NoError(t, err)
	cancelled, err := store.Cancel(ctx, id, p("alice"), false)
	require.NoError(t, err)

	assert.Equal(t, [2]int64{2, 120}, [2]int64{status.Entrants, status.Pot})
	assert.Equal(t, DuelCancelResult{Found: true, Cancelled: true, Refunded: 2, Total: 120}, cancelled)
	assert.Equal(t, map[string]int64{"alice": 500, "bob": 120}, wallet.snapshot())
}

func TestValkeyDuelPotIsDrawnAmongTheSeatsWithAViewerID(t *testing.T) {
	store, wallet, id := duelPotWithLegacySeats(t)
	ctx := t.Context()

	store.autoResolve(ctx, id)

	drawn, _, err := pkg_valkey.ReadJSON[DuelReceipt](ctx, store.client, duelKey(duelLastPrefix, id))
	require.NoError(t, err)
	assert.Equal(t, map[string]int64{"alice": 100, "bob": 20}, drawn.Stakes)
	want := map[string]int64{"alice": 400, "bob": 100}
	want[drawn.Winner] += 120
	assert.Equal(t, want, wallet.snapshot())
}

func TestParseDuelLedgerReadsEveryStoredFormat(t *testing.T) {
	ledger := map[string]string{
		"id:7":  "30:7:renamed",
		"bob":   "20:2",
		"carol": "5",
		"junk":  "points",
		"ghost": "0",
	}

	got := parseDuelLedger(ledger)

	assert.Equal(t, []DuelStake{
		{Login: "bob", ViewerID: 2, Stake: 20},
		{Login: "renamed", ViewerID: 7, Stake: 30},
	}, got)
	assert.Equal(t, DuelStake{Login: "renamed", ViewerID: 7, Stake: 30}, PickDuelStake(got, 30))
}

func TestDuelSeatsAreKeyedByViewerIDWhenKnown(t *testing.T) {
	assert.Equal(t, "id:7", DuelStake{Login: "a", ViewerID: 7}.ledgerField())
	assert.Equal(t, "a", DuelStake{Login: "a"}.ledgerField())
}

func TestValkeyDuelAcceptsByViewerIDAfterARename(t *testing.T) {
	store, _, id := duelStoreFor(t, map[string]int64{"alice": 100, "bob": 100})
	ctx := t.Context()
	_, err := store.Open(ctx, id, DuelOpenSpec{Kind: DuelChallenge, Opener: p("alice"), Challenged: p("bob"), Stake: 50})
	require.NoError(t, err)

	impostor, err := store.Accept(ctx, id, DuelParty{ID: duelViewerIDs["carol"], Login: "bob"})
	require.NoError(t, err)

	assert.Equal(t, DuelAcceptResult{Found: true, WrongUser: true}, impostor, "taking a stale login does not grant the challenge")
}
