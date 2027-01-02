// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package repository_test

import (
	"context"
	"testing"

	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"

	"github.com/stretchr/testify/require"
)

func TestCommandMoveReplaysOnlyOneRecipe(t *testing.T) {
	rig := newAlertRig(t, "command_recipe_replay")
	ctx := t.Context()
	req := commandsrpc.ModuleMove{Position: 1, UserID: "1001", Change: commandsrpc.ModuleChange{FromCommand: true, Name: "New recipe", Enabled: true, Definition: []byte(followFlow)}}
	created, err := rig.repo.MoveCommand(ctx, req, 1001)
	require.NoError(t, err)
	require.NotNil(t, created.Automation)
	repeat, err := rig.repo.MoveCommand(ctx, req, 1001)
	require.NoError(t, err)
	require.Equal(t, created.Automation.ID, repeat.Automation.ID)
	require.Equal(t, 1, rig.client.Automation.Query().CountX(ctx))
	req.Change.Name = "Other"
	_, err = rig.repo.MoveCommand(ctx, req, 1001)
	require.Error(t, err)
	remove := commandsrpc.ModuleMove{Position: 2, UserID: "1001", Change: commandsrpc.ModuleChange{AutomationID: created.Automation.ID, Revision: created.Automation.Revision}}
	for range 2 {
		result, err := rig.repo.MoveCommand(ctx, remove, 1001)
		require.NoError(t, err)
		require.True(t, result.Applied)
	}
	_, err = rig.repo.MoveCommand(ctx, req, 1001)
	require.Error(t, err)
	require.Zero(t, rig.client.Automation.Query().CountX(ctx))
	require.Equal(t, 1, rig.client.CommandCursor.Query().CountX(ctx))
	require.Len(t, rig.pub.On(data.SubjectAutomationChanged), 2)
	require.Len(t, rig.pub.On(data.SubjectModuleChanged), 1)
}

func TestCommandMoveFencesAnEditedAlert(t *testing.T) {
	rig := newAlertRig(t, "command_alert_fencing")
	rev := rig.seedAlerts(t, `{"followEnabled":"on","followMessage":"keep"}`)
	req := commandsrpc.ModuleMove{Position: 7, UserID: "1001", Change: commandsrpc.ModuleChange{Alert: "followEnabled", ModuleRevision: rev - 1}}
	for range 2 {
		result, err := rig.repo.MoveCommand(t.Context(), req, 1001)
		require.NoError(t, err)
		require.Equal(t, rpc.CodeConflict, result.Rejected)
	}
	require.Equal(t, "on", rig.alertConfig(t)["followEnabled"])
	req.Position++
	req.Change.ModuleRevision = rev
	for range 2 {
		result, err := rig.repo.MoveCommand(t.Context(), req, 1001)
		require.NoError(t, err)
		require.True(t, result.Applied)
		require.Equal(t, rev+1, result.Module.Revision)
	}
	require.Equal(t, "off", rig.alertConfig(t)["followEnabled"])
	require.Equal(t, "keep", rig.alertConfig(t)["followMessage"])
}

func TestMoveRejectsRetiredAccountAcrossRecreation(t *testing.T) {
	rig := newAlertRig(t, "retired_move")
	ctx := t.Context()
	epoch := int64(100)
	rig.modules.SetAccountInstanceResolver(func(context.Context, uint64) (int64, error) { return epoch, nil })
	req := commandsrpc.ModuleMove{Position: 1, UserID: "1001", AccountCreatedAt: epoch, Change: commandsrpc.ModuleChange{FromCommand: true, Name: "Recipe", Definition: []byte(followFlow)}}
	require.NoError(t, rig.modules.DeleteAccount(ctx, 1001, epoch))
	for _, owner := range []int64{100, 101} {
		epoch = owner
		refused, err := rig.repo.MoveCommand(ctx, req, 1001)
		require.NoError(t, err)
		require.Equal(t, rpc.CodeConflict, refused.Rejected)
		require.Zero(t, rig.client.Automation.Query().CountX(ctx))
	}
	req.AccountCreatedAt = epoch
	req.Position++
	result, err := rig.repo.MoveCommand(ctx, req, 1001)
	require.NoError(t, err)
	require.True(t, result.Applied)
}
