// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package agreements_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"ItsBagelBot/app/db/transactions/agreements"
	"ItsBagelBot/app/db/transactions/repository"
	"ItsBagelBot/app/db/transactions/rpc"
	"ItsBagelBot/app/db/transactions/tebex"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	giveaways "ItsBagelBot/internal/domain/rpc/giveaways"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
)

type ledger []repository.Agreement

func (l ledger) RunningAgreements(context.Context, time.Time) ([]repository.Agreement, error) {
	return l, nil
}

type provider struct {
	cancelled []string
}

func (p *provider) GetRecurring(_ context.Context, reference string) (tebex.RecurringPayment, error) {
	if reference == "unknown" {
		return tebex.RecurringPayment{}, tebex.ErrAgreementNotFound
	}
	return tebex.RecurringPayment{Reference: reference, Status: "Active", CancellationRequested: reference == "ending"}, nil
}

func (p *provider) CancelRecurring(_ context.Context, reference string) error {
	p.cancelled = append(p.cancelled, reference)
	return nil
}

const (
	open = iota + 1
	banned
	erased
	missing
	unavailable
)

func usersAnswering(t *testing.T) *rpc.UsersGiveawayClient {
	t.Helper()
	nc := testnats.Connect(t)
	replies := map[string]usersrpc.GiveawayCoverageReply{
		"1": {Coverage: &usersrpc.PremiumCoverage{}},
		"2": {Coverage: &usersrpc.PremiumCoverage{Banned: true}},
		"3": {Erased: true},
		"4": {Refusal: domainrpc.Refused(domainrpc.CodeNotFound, "user not found")},
		"5": {Refusal: domainrpc.Refused(domainrpc.CodeUnavailable, "database down")},
	}
	require.NoError(t, bus.Serve(bus.RPCWiring{NC: nc, Log: zap.NewNop()}, giveaways.UsersCoverageSubject,
		func(_ context.Context, req usersrpc.GiveawayCoverageRequest) usersrpc.GiveawayCoverageReply {
			return replies[req.UserID]
		}))
	require.NoError(t, nc.Flush())
	return rpc.NewUsersGiveawayClient(nc)
}

func TestSweepCancelsOnlyForClosedAccounts(t *testing.T) {
	users := usersAnswering(t)
	for _, tc := range []struct {
		name      string
		agreement repository.Agreement
		cancelled []string
		wantErr   string
	}{
		{"an open account keeps it", repository.Agreement{UserID: open, Reference: "running"}, nil, ""},
		{"a banned account", repository.Agreement{UserID: banned, Reference: "running"}, []string{"running"}, ""},
		{"a deleted account", repository.Agreement{UserID: erased, Reference: "running"}, []string{"running"}, ""},
		{"already cancelled", repository.Agreement{UserID: banned, Reference: "ending"}, nil, ""},
		{"unknown to Tebex", repository.Agreement{UserID: banned, Reference: "unknown"}, nil, ""},
		{"missing without an erasure record is reported", repository.Agreement{UserID: missing, Reference: "running"}, nil, "user not found"},
		{"missing and already cancelled", repository.Agreement{UserID: missing, Reference: "ending"}, nil, ""},
		{"users unavailable", repository.Agreement{UserID: unavailable, Reference: "running"}, nil, "database down"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tebexSide := &provider{}
			sweeper := agreements.Sweeper{Ledger: ledger{tc.agreement}, Accounts: users, Provider: tebexSide, Log: zap.NewNop()}
			err := sweeper.Sweep(t.Context(), time.Now())
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
			}
			assert.Equal(t, tc.cancelled, tebexSide.cancelled)
		})
	}
}

func TestSweepGoesOnAfterAFailure(t *testing.T) {
	tebexSide := &provider{}
	sweeper := agreements.Sweeper{Accounts: usersAnswering(t), Provider: tebexSide, Log: zap.NewNop(), Ledger: ledger{
		{UserID: unavailable, Reference: "first"}, {UserID: banned, Reference: "second"},
	}}
	require.ErrorContains(t, sweeper.Sweep(t.Context(), time.Now()), "first")
	assert.Equal(t, []string{"second"}, tebexSide.cancelled)
}
