// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	domain "ItsBagelBot/internal/domain/automation"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/web/console/platform/rpc"
)

func (f *FlowStore) moveToRecipe(ctx context.Context, req flowSave, definition domain.Definition) (FlowResult, error) {
	body, err := codec.Marshal(definition)
	if err != nil {
		return FlowResult{}, err
	}
	warnings, err := f.automationWarnings(ctx, req.userID, definition, req.move.Command.Name)
	if err != nil {
		return FlowResult{}, err
	}
	c := &req.move.Change
	c.Name, c.Preview, c.Definition = req.input.Name, req.input.Preview, body
	return f.convertCommand(ctx, req, warnings)
}

func (f *FlowStore) convertCommand(ctx context.Context, req flowSave, warnings []string) (FlowResult, error) {
	id := req.userID
	req.move.UserID = id
	req.move.Change.Enabled = req.input.Enabled
	s := f.s
	result, err := rpc.Request[commandsrpc.MoveReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.Commands + ".move", Body: req.move, Timeout: rpc.WriteTimeout})
	s.Fabric.Invalidate(automationListKey(id), modulesKey.For(id), commandsKey.For(id))
	if err != nil {
		return FlowResult{}, err
	}
	if !result.Applied {
		return rejectedMove(result), nil
	}
	s.EdgePurger.SchedulePurgeChannel(context.WithoutCancel(ctx), id)
	return movedFlow(req, result, warnings), nil
}

func rejectedMove(reply commandsrpc.MoveReply) FlowResult {
	switch reply.Rejected {
	case domainrpc.CodeNotFound:
		return flowRefuse("not_found")
	case domainrpc.CodeInvalid:
		return flowRefuse("invalid", reply.Issues...)
	default:
		return flowRefuse("conflict", reply.Issues...)
	}
}

func movedFlow(req flowSave, reply commandsrpc.MoveReply, warnings []string) FlowResult {
	switch {
	case reply.Command != nil:
		return flowOK(flowCommandFlow(*reply.Command), warnings)
	case reply.Automation != nil:
		return flowOK(flowAutomationFlow(*reply.Automation), warnings)
	case reply.Module != nil && req.target.Layer == "alert":
		return flowOK(flowAlertFlow(req.target.Alert, reply.Module), warnings)
	default:
		return flowConflict
	}
}
