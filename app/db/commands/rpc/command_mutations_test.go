// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"testing"

	"ItsBagelBot/app/db/commands/ent"
	"ItsBagelBot/app/db/commands/repository"
	"ItsBagelBot/internal/domain/event/data"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/codec"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type commandStore struct {
	client *ent.Client
	nc     *nats.Conn
	pub    *bustest.Publisher
}

func newCommandStore(t *testing.T) commandStore {
	t.Helper()
	s := commandStore{client: dashboardStore(t, false), nc: bustest.NATS(t), pub: bustest.NewPublisher()}
	repo := repository.NewCommands(s.client, s.pub, nil, zap.NewNop())
	t.Cleanup(func() { require.NoError(t, repo.Close(context.Background())) })
	w := Wiring{RPCWiring: bus.RPCWiring{NC: s.nc, Log: zap.NewNop()}, Commands: repo}
	require.NoError(t, SubscribeDashboard(w, "commands"))
	return s
}

func TestSetActivePreservesCommittedCommand(t *testing.T) {
	s := newCommandStore(t)
	ctx := t.Context()
	original := s.client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("latest").
		SetAliases([]string{"hi"}).SetPerm("mod").SetUses(data.MaxCounter).SetAllowedUserID(42).SaveX(ctx)
	request := commandsrpc.SetActiveRequest{UserID: "1001", Name: "!Hello", IsActive: false}
	reply, err := bus.RequestJSON[commandsrpc.SetActiveReply](ctx, s.nc, "commands.set_active", request)
	require.NoError(t, err)
	got := s.client.Commands.GetX(ctx, original.ID)
	require.False(t, got.IsActive)
	require.Equal(t, original.Response, got.Response)
	require.Equal(t, original.Aliases, got.Aliases)
	want := repository.CommandView{CommandID: original.ID, Revision: 2, Name: "hello", Aliases: []string{"hi"}, Response: "latest", Perm: "mod", AllowedUserID: "42", Uses: data.MaxCounter, CreatedAt: original.CreatedAt.Unix()}
	require.Equal(t, want, reply.Command)
	s.checkPublished(t, want)
}

func (s commandStore) checkPublished(t *testing.T, want repository.CommandView) {
	t.Helper()
	events := s.pub.On(data.SubjectCommandChanged)
	require.Len(t, events, 1)
	var row data.CommandChangedDTO
	require.NoError(t, codec.Unmarshal(events[0].Payload, &row))
	require.Equal(t, want.Response, row.Response)
	require.Equal(t, want.IsActive, row.IsActive)
	require.Equal(t, want.Uses, row.Uses)
}

func TestSetActiveCannotInsertOrTouchAnotherOwner(t *testing.T) {
	s := newCommandStore(t)
	ctx := t.Context()
	s.client.Commands.Create().SetUserID(1002).SetName("hello").SetResponse("other").SaveX(ctx)
	req := commandsrpc.SetActiveRequest{UserID: "1001", Name: "hello", IsActive: false}
	_, err := bus.RequestJSON[commandsrpc.SetActiveReply](ctx, s.nc, "commands.set_active", req)
	require.True(t, bus.NotFoundReply(err), "error: %v", err)
	row := s.client.Commands.Query().OnlyX(ctx)
	require.True(t, row.IsActive)
	require.Empty(t, s.pub.On(data.SubjectCommandChanged))
}

func TestDashboardRestoreIsInsertOnly(t *testing.T) {
	s := newCommandStore(t)
	ctx := t.Context()
	req := commandsrpc.DashboardRequest{UserID: "1001", Name: "hello", Response: "live", Perm: "everyone", IsActive: true}
	reply, err := bus.RequestJSON[commandsrpc.DashboardReply](ctx, s.nc, "commands.restore", req)
	require.NoError(t, err)
	require.True(t, reply.Restored)
	req.Response, req.RestoreUses = "old", data.MaxCounter
	for _, subject := range []string{"commands.restore", "commands.upsert"} {
		_, err := bus.RequestJSON[commandsrpc.DashboardReply](ctx, s.nc, subject, req)
		var refusal bus.RPCReplyError
		require.ErrorAs(t, err, &refusal)
		require.Equal(t, domainrpc.CodeConflict, refusal.Code)
	}
	row := s.client.Commands.Query().OnlyX(ctx)
	require.Equal(t, "live", row.Response)
	require.Zero(t, row.Uses)
}

func TestGuardedCommandDeleteRejectsEditsAndNameReuse(t *testing.T) {
	s := newCommandStore(t)
	ctx := t.Context()
	req := commandsrpc.DashboardRequest{UserID: "1001", Name: "hello", Response: "first", Perm: "everyone"}
	write := func() commandsrpc.DashboardRequest {
		reply, err := bus.RequestJSON[commandsrpc.DashboardReply](ctx, s.nc, "commands.upsert", req)
		require.NoError(t, err)
		require.NotNil(t, reply.Command)
		return commandsrpc.DashboardRequest{UserID: req.UserID, Name: req.Name, ExpectedID: reply.Command.CommandID, ExpectedRev: reply.Command.Revision}
	}
	remove := func(target commandsrpc.DashboardRequest) error {
		_, err := bus.RequestJSON[commandsrpc.DashboardReply](ctx, s.nc, "commands.delete", target)
		return err
	}
	initial := write()
	req.Response = "second"
	edited := write()
	require.Equal(t, initial.ExpectedID, edited.ExpectedID)
	require.Greater(t, edited.ExpectedRev, initial.ExpectedRev)
	require.Error(t, remove(initial))
	require.NoError(t, remove(edited))
	replacement := write()
	require.NotEqual(t, initial.ExpectedID, replacement.ExpectedID)
	require.Error(t, remove(initial))
	require.NoError(t, remove(replacement))
}

func TestStaleCommandEditorCannotSaveRenameOrToggle(t *testing.T) {
	s := newCommandStore(t)
	ctx := t.Context()
	row := s.client.Commands.Create().SetUserID(1001).SetName("hello").SetResponse("current").SetRevision(2).SaveX(ctx)
	stale := commandsrpc.DashboardRequest{UserID: "1001", Name: "hello", Response: "stale", Perm: "everyone", ExpectedID: row.ID, ExpectedRev: 1}
	rename := stale
	rename.Name, rename.OriginalName = "other", "hello"
	toggle := commandsrpc.SetActiveRequest{UserID: "1001", Name: "hello", ExpectedID: row.ID, ExpectedRev: 1, IsActive: false}
	for _, tc := range []struct {
		subject string
		body    any
	}{
		{"commands.upsert", stale}, {"commands.upsert", rename}, {"commands.set_active", toggle},
	} {
		_, err := bus.RequestJSON[commandsrpc.DashboardReply](ctx, s.nc, tc.subject, tc.body)
		var refusal bus.RPCReplyError
		require.ErrorAs(t, err, &refusal)
		require.Equal(t, domainrpc.CodeConflict, refusal.Code)
	}
	require.Equal(t, row.Revision, s.client.Commands.GetX(ctx, row.ID).Revision)
	require.Empty(t, s.pub.On(data.SubjectCommandChanged))
}
