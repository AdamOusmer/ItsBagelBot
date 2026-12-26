// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"ItsBagelBot/app/db/transactions/tebex"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBasketBudget(t *testing.T) {
	if want := 15 * time.Second; basketBudget != want {
		t.Fatalf("basketBudget = %v, want %v", basketBudget, want)
	}
}

type fakeCoverage struct {
	value usersrpc.PremiumCoverage
	err   error
}

func (f fakeCoverage) Coverage(context.Context, uint64) (usersrpc.PremiumCoverage, error) {
	return f.value, f.err
}

type fakeAwards struct {
	found bool
	err   error
}

func (f fakeAwards) HasUndeliveredAward(context.Context, uint64) (bool, error) {
	return f.found, f.err
}

type fakeAgreements map[string]tebex.RecurringPayment

const unreachableAgreement = "unreachable"

func (f fakeAgreements) GetRecurring(_ context.Context, reference string) (tebex.RecurringPayment, error) {
	if reference == unreachableAgreement {
		return tebex.RecurringPayment{}, errors.New("tebex unavailable")
	}
	agreement, found := f[reference]
	if !found {
		return tebex.RecurringPayment{}, tebex.ErrAgreementNotFound
	}
	return agreement, nil
}

func (f fakeAgreements) PauseRecurring(context.Context, string, time.Time) (tebex.RecurringPayment, error) {
	return tebex.RecurringPayment{}, errors.New("checkout never pauses an agreement")
}

func (f fakeAgreements) CancelRecurring(context.Context, string) error {
	return errors.New("checkout never cancels an agreement")
}

func storedAgreement(reference string) fakeCoverage {
	return fakeCoverage{value: usersrpc.PremiumCoverage{Status: "free", RecurringReference: &reference}}
}

func TestCheckoutGuardAllow(t *testing.T) {
	paidUntil := time.Now().UTC().Add(time.Hour)
	expired := time.Now().UTC().Add(-time.Hour)
	agreements := fakeAgreements{
		"active":    {Status: "Active"},
		"paused":    {Status: "Paused"},
		"expired":   {Status: "Expired"},
		"cancelled": {Status: "Cancelled", Cancelled: true},
		"ending":    {Status: "Active", CancellationRequested: true},
	}
	tests := []struct {
		name     string
		coverage fakeCoverage
		awards   fakeAwards
		wantErr  error
	}{
		{"coverage outage", fakeCoverage{err: errors.New("users unavailable")}, fakeAwards{}, errors.New("could not verify premium coverage")},
		{"award read outage", fakeCoverage{}, fakeAwards{err: errors.New("database unavailable")}, errors.New("could not verify premium coverage")},
		{"billing uncertain", fakeCoverage{value: usersrpc.PremiumCoverage{BillingUncertain: true}}, fakeAwards{}, errors.New("could not verify premium coverage")},
		{"active grant", fakeCoverage{value: usersrpc.PremiumCoverage{Grants: []usersrpc.PremiumGrant{{EndAt: paidUntil}}}}, fakeAwards{}, errAlreadyPremium},
		{"grant that starts later", fakeCoverage{value: usersrpc.PremiumCoverage{Grants: []usersrpc.PremiumGrant{{StartAt: paidUntil, EndAt: paidUntil.AddDate(0, 1, 0)}}}}, fakeAwards{}, errAlreadyPremium},
		{"expired coverage", fakeCoverage{value: usersrpc.PremiumCoverage{PaidThrough: &expired, Grants: []usersrpc.PremiumGrant{{EndAt: expired}}}}, fakeAwards{}, nil},
		{"paid coverage", fakeCoverage{value: usersrpc.PremiumCoverage{PaidThrough: &paidUntil}}, fakeAwards{}, errAlreadyPremium},
		{"undelivered award", fakeCoverage{}, fakeAwards{found: true}, errAlreadyPremium},
		{"VIP without paid coverage", fakeCoverage{value: usersrpc.PremiumCoverage{Status: "vip", IsActive: true}}, fakeAwards{}, errAlreadyPremium},
		{"banned without paid coverage", fakeCoverage{value: usersrpc.PremiumCoverage{Banned: true, IsActive: true}}, fakeAwards{}, errAlreadyPremium},
		{"active agreement on a free account", storedAgreement("active"), fakeAwards{}, errAlreadyPremium},
		{"paused agreement on a free account", storedAgreement("paused"), fakeAwards{}, errAlreadyPremium},
		{"expired agreement", storedAgreement("expired"), fakeAwards{}, nil},
		{"cancelled agreement", storedAgreement("cancelled"), fakeAwards{}, nil},
		{"agreement that will not renew", storedAgreement("ending"), fakeAwards{}, nil},
		{"agreement Tebex does not know", storedAgreement("unknown"), fakeAwards{}, nil},
		{"agreement lookup outage", storedAgreement(unreachableAgreement), fakeAwards{}, errors.New("could not verify premium coverage")},
		{"eligible account", fakeCoverage{}, fakeAwards{}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			guard := &CheckoutGuard{Coverage: tc.coverage, Awards: tc.awards, Agreements: agreements}
			err := guard.Allow(context.Background(), 7)
			switch tc.wantErr {
			case nil:
				require.NoError(t, err)
			case errAlreadyPremium:
				require.ErrorIs(t, err, errAlreadyPremium)
			default:
				require.EqualError(t, err, tc.wantErr.Error())
			}
		})
	}
}
