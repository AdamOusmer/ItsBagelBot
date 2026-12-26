// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"testing"
	"time"

	"ItsBagelBot/app/db/users/rpc"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	giveaways "ItsBagelBot/internal/domain/rpc/giveaways"
	usersrpc "ItsBagelBot/internal/domain/rpc/users"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestCoverageTellsErasedAccountsFromUnknownOnes(t *testing.T) {
	h := newHarness(t)
	h.users(1, time.Now())
	deleted := time.Now()
	const erased, registeredAgain = "8001", "9000"
	for _, id := range []uint64{8001, 9000} {
		h.client.LifecycleErasure.Create().SetUserID(id).SetAccountCreatedAt(111).SetDeletedAt(deleted).SaveX(t.Context())
	}
	require.NoError(t, rpc.SubscribeGiveaways(rpc.Wiring{RPCWiring: bus.RPCWiring{NC: h.nc, Log: zap.NewNop()}, Repo: h.repo}))
	coverage := func(id string, since time.Time) usersrpc.GiveawayCoverageReply {
		return call[usersrpc.GiveawayCoverageReply](t, h, giveaways.UsersCoverageSubject, usersrpc.GiveawayCoverageRequest{UserID: id, ErasedSince: since})
	}
	before, after := deleted.Add(-time.Hour), deleted.Add(time.Hour)

	for _, id := range []string{erased, registeredAgain} {
		assert.Equal(t, usersrpc.GiveawayCoverageReply{Erased: true}, coverage(id, before), id)
	}
	for _, since := range []time.Time{after, {}} {
		assert.NotNil(t, coverage(registeredAgain, since).Coverage, since)
		assert.Equal(t, domainrpc.CodeNotFound, coverage(erased, since).Code, since)
	}
	assert.Equal(t, domainrpc.CodeNotFound, coverage(absentTarget, before).Code)
}
