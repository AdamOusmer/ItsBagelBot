// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"crypto/sha256"
	"math"
	"testing"
	"time"

	"ItsBagelBot/app/db/loyalty/ent/balancecredit"
	loyaltyrepo "ItsBagelBot/app/db/loyalty/repository"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"github.com/stretchr/testify/require"
)

func TestBalanceCreditReplaysLegacyReceipt(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	ctx := t.Context()
	credit := loyaltyrepo.BalanceCredit{UserID: 42, ViewerID: 7, ViewerLogin: "winner", Value: 10, Key: "raffle:old:1", AccountCreatedAt: 11}
	keyHash := sha256.Sum256([]byte(credit.Key))
	payload := [24]byte{7: 7, 15: 10, 23: 11}
	payloadHash := sha256.Sum256(payload[:])
	reply := []byte(`{"viewer_id":"7","viewer_login":"winner","points":10,"points_exact":"10","watch_seconds":0}`)
	err := raw.BalanceCredit.Create().SetID(credit.UserID).SetKeyHash(keyHash[:]).SetPayloadHash(payloadHash[:]).SetAccountCreatedAt(credit.AccountCreatedAt).SetBalanceReply(reply).SetCreatedAt(time.Now().UnixMilli()).Exec(ctx)
	require.NoError(t, err)

	result, err := r.BalanceCredit(ctx, credit)
	require.NoError(t, err)
	require.Equal(t, loyaltyrepo.CreditResult{Replayed: true,
		Balance: &loyaltyrpc.Balance{ViewerID: "7", ViewerLogin: "winner", Points: 10, PointsExact: "10"}}, result)
}

func TestBalanceCreditReplaysOriginalStanding(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*loyaltyrepo.BalanceCredit)
		wantErr error
	}{
		{name: "same payload", change: func(*loyaltyrepo.BalanceCredit) {}},
		{name: "different value", change: func(c *loyaltyrepo.BalanceCredit) { c.Value++ }, wantErr: loyaltyrepo.ErrCreditKeyMismatch},
		{name: "different viewer", change: func(c *loyaltyrepo.BalanceCredit) { c.ViewerID++ }, wantErr: loyaltyrepo.ErrCreditKeyMismatch},
		{name: "different display login", change: func(c *loyaltyrepo.BalanceCredit) { c.ViewerLogin = "newlogin" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := sqliteRetentionRepo(t)
			ctx := t.Context()
			credit := loyaltyrepo.BalanceCredit{UserID: 42, ViewerID: 7, ViewerLogin: "Viewer", Value: 10, Key: "raffle:one:1"}
			first, err := r.BalanceCredit(ctx, credit)
			require.NoError(t, err)
			require.False(t, first.Replayed)
			require.EqualValues(t, 10, first.Balance.Points)
			_, _, err = r.BalanceAdjustViewer(ctx, loyaltyrepo.BalanceAdjustment{UserID: 42, ViewerID: 7, ViewerLogin: "updated", Value: 20})
			require.NoError(t, err)

			tc.change(&credit)
			result, err := r.BalanceCredit(ctx, credit)
			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr == nil {
				require.Equal(t, loyaltyrepo.CreditResult{Balance: first.Balance, Replayed: true}, result)
			}
			row, _, err := r.BalanceGet(ctx, 42, 7)
			require.NoError(t, err)
			require.EqualValues(t, 30, row.Points)
		})
	}
}

func TestBalanceCreditFencesAccountInstances(t *testing.T) {
	for _, tc := range []struct {
		name, key           string
		expected, recreated int64
		retire              bool
		wantErr             error
	}{
		{name: "current instance", key: "raffle:one:2", expected: 10},
		{name: "future instance", key: "raffle:one:2", expected: 11, wantErr: loyaltyrepo.ErrCreditAccountMismatch},
		{name: "retired account", key: "raffle:one:1", expected: 10, retire: true, wantErr: loyaltyrepo.ErrCreditAccountRetired},
		{name: "old instance replay", key: "raffle:one:1", expected: 10, retire: true, recreated: 11, wantErr: loyaltyrepo.ErrCreditAccountMismatch},
		{name: "zero instance with unused key", key: "raffle:one:2", retire: true, recreated: 11, wantErr: loyaltyrepo.ErrCreditAccountMismatch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := sqliteRetentionRepo(t)
			ctx := t.Context()
			require.NoError(t, r.RestoreUser(ctx, 42, 10))
			credit := loyaltyrepo.BalanceCredit{UserID: 42, ViewerID: 7, Value: 10, Key: "raffle:one:1", AccountCreatedAt: 10}
			_, err := r.BalanceCredit(ctx, credit)
			require.NoError(t, err)

			if tc.retire {
				require.NoError(t, r.DeleteAccount(ctx, 42, 10))
			}
			if tc.recreated != 0 {
				require.NoError(t, r.RestoreUser(ctx, 42, tc.recreated))
			}
			credit.AccountCreatedAt = tc.expected
			credit.Key = tc.key
			_, err = r.BalanceCredit(ctx, credit)
			require.ErrorIs(t, err, tc.wantErr)
			_, found, err := r.BalanceGet(ctx, 42, 7)
			require.NoError(t, err)
			require.Equal(t, !tc.retire, found)
		})
	}
}

func TestBalanceCreditReplaysAfterFirstWatchAward(t *testing.T) {
	r, _ := sqliteRetentionRepo(t)
	ctx := t.Context()
	credit := loyaltyrepo.BalanceCredit{UserID: 42, ViewerID: 7, Value: 10, Key: "raffle:new:1", AccountCreatedAt: 10}
	first, err := r.BalanceCredit(ctx, credit)
	require.NoError(t, err)
	require.NoError(t, r.ApplyWatchAward(ctx, watchAward(credit.UserID, credit.ViewerID, credit.AccountCreatedAt)))

	replay, err := r.BalanceCredit(ctx, credit)
	require.NoError(t, err)
	require.Equal(t, loyaltyrepo.CreditResult{Balance: first.Balance, Replayed: true}, replay)

	standing, found, err := r.BalanceGet(ctx, 42, 7)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, int64(20), standing.Points)
}

func TestBalanceCreditPrunesOnlyExpiredMarkers(t *testing.T) {
	r, raw := sqliteRetentionRepo(t)
	ctx := t.Context()
	credit := loyaltyrepo.BalanceCredit{UserID: 42, ViewerID: 7, Value: 10, Key: "raffle:one:1"}
	_, err := r.BalanceCredit(ctx, credit)
	require.NoError(t, err)
	err = raw.BalanceCredit.Update().SetCreatedAt(time.Now().Add(-25*time.Hour - time.Minute).UnixMilli()).Exec(ctx)
	require.NoError(t, err)
	credit.Key = "raffle:one:2"
	_, err = r.BalanceCredit(ctx, credit)
	require.NoError(t, err)
	keyHash := sha256.Sum256([]byte(credit.Key))
	err = raw.BalanceCredit.Update().Where(balancecredit.KeyHashEQ(keyHash[:])).SetCreatedAt(time.Now().Add(-24*time.Hour - 30*time.Minute).UnixMilli()).Exec(ctx)
	require.NoError(t, err)

	require.NoError(t, r.PruneBalanceCredits(ctx))
	for _, tc := range []struct {
		key      string
		points   int64
		replayed bool
	}{{"raffle:one:1", 30, false}, {"raffle:one:2", 20, true}} {
		credit.Key = tc.key
		got, err := r.BalanceCredit(ctx, credit)
		require.NoError(t, err)
		require.Equal(t, tc.replayed, got.Replayed)
		require.Equal(t, tc.points, got.Balance.Points)
	}
}

func TestBalanceCreditOverflowLeavesKeyAvailable(t *testing.T) {
	r, _ := sqliteRetentionRepo(t)
	ctx := t.Context()
	credit := loyaltyrepo.BalanceCredit{UserID: 42, ViewerID: 7, Value: math.MaxInt64, Key: "raffle:one:1"}
	_, err := r.BalanceCredit(ctx, credit)
	require.NoError(t, err)
	credit.Key = "raffle:one:2"
	_, err = r.BalanceCredit(ctx, credit)
	require.ErrorIs(t, err, loyaltyrepo.ErrInvalidInput)

	_, _, err = r.BalanceAdjustViewer(ctx, loyaltyrepo.BalanceAdjustment{UserID: 42, ViewerID: 7, ViewerLogin: "viewer", Absolute: true})
	require.NoError(t, err)
	got, err := r.BalanceCredit(ctx, credit)
	require.NoError(t, err)
	require.EqualValues(t, math.MaxInt64, got.Balance.Points)
	require.Equal(t, "viewer", got.Balance.ViewerLogin)
}

func TestBalanceCreditPinsFirstKnownAccountBeforeWatch(t *testing.T) {
	for _, initial := range []int64{0, 100} {
		t.Run(map[int64]string{0: "legacy", 100: "fresh"}[initial], func(t *testing.T) {
			r, _ := sqliteRetentionRepo(t)
			ctx := t.Context()
			credit := loyaltyrepo.BalanceCredit{UserID: 42, ViewerID: 7, Value: 50, Key: "raffle:old:1", AccountCreatedAt: initial}
			_, err := r.BalanceCredit(ctx, credit)
			require.NoError(t, err)
			credit.AccountCreatedAt = 100
			credit.Key = "raffle:old:2"
			_, err = r.BalanceCredit(ctx, credit)
			require.NoError(t, err)

			credit.AccountCreatedAt = 200
			credit.Key = "raffle:new:1"
			_, err = r.BalanceCredit(ctx, credit)
			require.ErrorIs(t, err, loyaltyrepo.ErrCreditAccountMismatch)
			require.NoError(t, r.RestoreUser(ctx, 42, 200))
			current, err := r.BalanceCredit(ctx, credit)
			require.NoError(t, err)
			require.EqualValues(t, 50, current.Balance.Points)

			require.NoError(t, r.DeleteAccount(ctx, 42, 100))
			balance, found, err := r.BalanceGet(ctx, 42, 7)
			require.NoError(t, err)
			require.True(t, found)
			require.EqualValues(t, 50, balance.Points)
		})
	}
}
