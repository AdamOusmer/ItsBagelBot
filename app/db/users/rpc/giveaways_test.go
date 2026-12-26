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
	h.client.LifecycleErasure.Create().SetUserID(8001).SetAccountCreatedAt(111).SetDeletedAt(deleted).SaveX(t.Context())
	require.NoError(t, rpc.SubscribeGiveaways(rpc.Wiring{RPCWiring: bus.RPCWiring{NC: h.nc, Log: zap.NewNop()}, Repo: h.repo}))
	coverage := func(id string, since time.Time) usersrpc.GiveawayCoverageReply {
		return call[usersrpc.GiveawayCoverageReply](t, h, giveaways.UsersCoverageSubject, usersrpc.GiveawayCoverageRequest{UserID: id, ErasedSince: since})
	}
	before := deleted.Add(-time.Hour)

	assert.NotNil(t, coverage("9000", before).Coverage)
	assert.Equal(t, usersrpc.GiveawayCoverageReply{Erased: true}, coverage("8001", before))
	for id, since := range map[string]time.Time{absentTarget: before, "8001": deleted.Add(time.Hour)} {
		assert.Equal(t, domainrpc.CodeNotFound, coverage(id, since).Code, id)
	}
}
