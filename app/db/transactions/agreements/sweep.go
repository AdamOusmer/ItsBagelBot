// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package agreements

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"ItsBagelBot/app/db/transactions/repository"
	"ItsBagelBot/app/db/transactions/tebex"
	"ItsBagelBot/pkg/bus"
)

const (
	sweepInterval      = 15 * time.Minute
	longestQuietPeriod = 400 * 24 * time.Hour
)

type Ledger interface {
	RunningAgreements(ctx context.Context, since time.Time) ([]repository.Agreement, error)
}

type Accounts interface {
	ClosedSince(ctx context.Context, userID uint64, since time.Time) (bool, error)
}

type Provider interface {
	GetRecurring(ctx context.Context, reference string) (tebex.RecurringPayment, error)
	CancelRecurring(ctx context.Context, reference string) error
}

type Sweeper struct {
	Ledger   Ledger
	Accounts Accounts
	Provider Provider
	Log      *zap.Logger
}

func (s Sweeper) Run(ctx context.Context) {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()
	for {
		if err := s.Sweep(ctx, time.Now()); err != nil && ctx.Err() == nil {
			s.Log.Error("cancelling the subscriptions of closed accounts failed", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s Sweeper) Sweep(ctx context.Context, now time.Time) error {
	running, err := s.Ledger.RunningAgreements(ctx, now.Add(-longestQuietPeriod))
	if err != nil {
		return err
	}
	var errs []error
	for _, agreement := range running {
		if err := s.cancelIfClosed(ctx, agreement); err != nil {
			errs = append(errs, fmt.Errorf("agreement %s: %w", agreement.Reference, err))
		}
	}
	return errors.Join(errs...)
}

func (s Sweeper) cancelIfClosed(ctx context.Context, agreement repository.Agreement) error {
	closed, accountErr := s.Accounts.ClosedSince(ctx, agreement.UserID, agreement.Since)
	missing := bus.NotFoundReply(accountErr)
	if !closed && !missing {
		return accountErr
	}
	settled, err := s.settled(ctx, agreement.Reference)
	if err != nil || settled {
		return err
	}
	// An account missing without a later erasure record may be lost data, so its subscription is only reported.
	if missing {
		return accountErr
	}
	if err := s.Provider.CancelRecurring(ctx, agreement.Reference); err != nil {
		return err
	}
	s.Log.Info("cancelled the subscription of a closed account", zap.Uint64("user_id", agreement.UserID), zap.String("reference", agreement.Reference))
	return nil
}

func (s Sweeper) settled(ctx context.Context, reference string) (bool, error) {
	payment, err := s.Provider.GetRecurring(ctx, reference)
	if errors.Is(err, tebex.ErrAgreementNotFound) {
		s.Log.Warn("tebex does not know the subscription of a closed account", zap.String("reference", reference))
		return true, nil
	}
	return payment.Settled(), err
}
