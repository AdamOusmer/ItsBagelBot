// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"testing"
	"time"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func commandsResponder(t *testing.T, verb commandVerb, reply commandsrpc.DashboardReply) (*CommandsRPC, <-chan commandsrpc.DashboardRequest) {
	t.Helper()
	s, err := server.NewServer(&server.Options{Host: "127.0.0.1", Port: -1, NoLog: true, NoSigs: true})
	require.NoError(t, err)
	s.Start()
	require.True(t, s.ReadyForConnections(5*time.Second))
	t.Cleanup(s.Shutdown)
	nc, err := nats.Connect(s.ClientURL())
	require.NoError(t, err)
	t.Cleanup(nc.Close)
	got := make(chan commandsrpc.DashboardRequest, 1)
	_, err = nc.Subscribe("test.commands"+string(verb), func(msg *nats.Msg) {
		var req commandsrpc.DashboardRequest
		if codec.Unmarshal(msg.Data, &req) == nil {
			got <- req
		}
		body, _ := codec.Marshal(reply)
		_ = msg.Respond(body)
	})
	require.NoError(t, err)
	require.NoError(t, nc.Flush())
	return NewCommandsRPC(nc, "test.commands"), got
}

func TestCommandsRPCWritesNameTheCommandVersion(t *testing.T) {
	cmd := projection.Command{
		CommandID: 7, Revision: 3,
		Name: "hello", Aliases: []string{"hey"}, Response: "Hi!", IsActive: false, StreamOnlineOnly: true,
		Perm: "vip", Cooldown: 30, UserCooldown: 5, AllowedUserID: "77", BumpCounter: "hits", Uses: 9,
	}
	wholeRow := commandsrpc.DashboardRequest{
		ExpectedID: 7, ExpectedRev: 3,
		UserID: "100", Name: "hello", Aliases: []string{"hey"}, Response: "Hi!", IsActive: false, StreamOnlineOnly: true,
		Perm: "vip", Cooldown: 30, UserCooldown: 5, AllowedUserID: "77", BumpCounter: "hits",
	}
	cases := []struct {
		verb  commandVerb
		write func(*CommandsRPC, context.Context, string, projection.Command) (bool, error)
		want  commandsrpc.DashboardRequest
	}{
		{".upsert", (*CommandsRPC).Upsert, wholeRow},
		{".restore", (*CommandsRPC).Create, wholeRow},
		{".delete", (*CommandsRPC).Delete, commandsrpc.DashboardRequest{ExpectedID: 7, ExpectedRev: 3, UserID: "100", Name: "hello"}},
	}
	for _, tc := range cases {
		t.Run(string(tc.verb), func(t *testing.T) {
			rpc, got := commandsResponder(t, tc.verb, commandsrpc.DashboardReply{})

			applied, err := tc.write(rpc, t.Context(), "100", cmd)

			require.NoError(t, err)
			assert.True(t, applied)
			assert.Equal(t, tc.want, <-got)
		})
	}
}

func TestCommandsRPCUpsertReturnsTheServiceError(t *testing.T) {
	rpc, _ := commandsResponder(t, ".upsert", commandsrpc.DashboardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "invalid perm")})

	_, err := rpc.Upsert(t.Context(), "100", projection.Command{CommandID: 7, Revision: 3, Name: "hello", Response: "Hi!", Perm: "everyone"})

	assert.ErrorContains(t, err, "invalid perm")
}

func TestCommandsRPCCreateReportsWhetherTheNameWasFree(t *testing.T) {
	cases := []struct {
		name    string
		reply   commandsrpc.DashboardReply
		created bool
		failed  bool
	}{
		{name: "a free name is created", reply: commandsrpc.DashboardReply{Restored: true}, created: true},
		{name: "a taken name is not created", reply: commandsrpc.DashboardReply{Refusal: domainrpc.Refused(domainrpc.CodeConflict, "command already exists")}},
		{name: "any other refusal is an error", reply: commandsrpc.DashboardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "invalid restore")}, failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rpc, _ := commandsResponder(t, ".restore", tc.reply)

			created, err := rpc.Create(t.Context(), "100", projection.Command{Name: "hello", Response: "Hi!", Perm: "everyone"})

			assert.Equal(t, tc.created, created)
			assert.Equal(t, tc.failed, err != nil, "%v", err)
		})
	}
}
