// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc_test

import (
	"context"
	"testing"
	"time"

	"ItsBagelBot/app/db/users/ent"
	"ItsBagelBot/app/db/users/ent/enttest"
	"ItsBagelBot/app/db/users/repository"
	"ItsBagelBot/app/db/users/rpc"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/testdb"
	"ItsBagelBot/internal/testnats"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestWatchProjectionDistinguishesDeletedUserFromUnavailableSource(t *testing.T) {
	nc := testnats.Connect(t)
	client := testdb.Open(t, "watch-projection-rpc", func(d, dsn string) *ent.Client { return enttest.Open(t, d, dsn) })
	repo := repository.NewUsers(repository.UsersConfig{Client: client, Pub: bustest.NewPublisher(), Log: zap.NewNop()})
	t.Cleanup(func() { repo.Close(context.Background()) })
	require.NoError(t, rpc.SubscribeProjection(rpc.Wiring{RPCWiring: bus.RPCWiring{NC: nc, Queue: "projection-test", Log: zap.NewNop()}, Repo: repo}, "projection.users.get"))
	require.NoError(t, nc.Flush())
	request := func(id string, fresh bool) projection.UserReply {
		body, err := codec.Marshal(projection.Request{UserID: id, FreshAccount: fresh})
		require.NoError(t, err)
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		msg, err := bus.RequestWithContext(ctx, nc, "projection.users.get", body)
		require.NoError(t, err)
		var reply projection.UserReply
		require.NoError(t, codec.Unmarshal(msg.Data, &reply))
		return reply
	}
	client.User.Create().SetID(1001).SetUsername("new").SetEmail("new@example.invalid").ExecX(t.Context())
	cached := request("1001", false)
	require.Positive(t, cached.AccountCreatedAt)
	fresh := request("1001", true)
	require.True(t, fresh.FreshAccount)
	require.Equal(t, cached.AccountCreatedAt, fresh.AccountCreatedAt)
	client.User.DeleteOneID(1001).ExecX(t.Context())
	require.Equal(t, domainrpc.CodeNotFound, request("1003", false).Code)
	missing := request("1001", true)
	require.True(t, missing.FreshAccount)
	require.Equal(t, domainrpc.CodeNotFound, missing.Code)
	require.Equal(t, "1001", missing.UserID)
	require.Zero(t, missing.AccountCreatedAt)
	require.NoError(t, client.Close())
	unavailable := request("1002", true)
	require.NotEmpty(t, unavailable.Error)
	require.NotEqual(t, domainrpc.CodeNotFound, unavailable.Code, "a failed authority must never authorize destructive cleanup")
}
