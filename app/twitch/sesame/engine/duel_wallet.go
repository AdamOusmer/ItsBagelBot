// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"

	"ItsBagelBot/internal/analytics"
	catalog "ItsBagelBot/internal/domain/analytics"
)

type LoyaltyWallet struct {
	analytics *analytics.Recorder
	loyalty   LoyaltyStore
}

func NewLoyaltyWallet(loyalty LoyaltyStore) *LoyaltyWallet { return &LoyaltyWallet{loyalty: loyalty} }

func (w *LoyaltyWallet) Debit(ctx context.Context, debit PointDebit) (bool, bool, error) {
	out, err := w.loyalty.BalanceDebit(ctx, debit)
	if err == nil && out.Spent {
		w.analytics.AddContext(ctx, catalog.PointsFlows, 1, "duel_stake")
	}
	return out.Balance.ViewerID != "", out.Spent, err
}

func (w *LoyaltyWallet) Credit(ctx context.Context, credit PointCredit) (int64, error) {
	out, err := w.loyalty.BalanceCredit(ctx, credit)
	return out.Balance.Points, err
}
