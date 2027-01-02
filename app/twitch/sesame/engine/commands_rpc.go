// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"

	"github.com/nats-io/nats.go"
)

const commandsRPCTimeout = 2 * time.Second

type commandVerb string

type CommandsRPC struct {
	nc     *nats.Conn
	prefix string
}

func NewCommandsRPC(nc *nats.Conn, prefix string) *CommandsRPC {
	return &CommandsRPC{nc: nc, prefix: prefix}
}

func (c *CommandsRPC) Create(ctx context.Context, userID string, cmd projection.Command) (bool, error) {
	return c.send(ctx, ".restore", commandRequest(userID, cmd))
}

func (c *CommandsRPC) Upsert(ctx context.Context, userID string, cmd projection.Command) (bool, error) {
	return c.sendVersioned(ctx, ".upsert", commandRequest(userID, cmd))
}

func (c *CommandsRPC) Delete(ctx context.Context, userID string, cmd projection.Command) (bool, error) {
	return c.sendVersioned(ctx, ".delete", commandsrpc.DashboardRequest{UserID: userID, Name: cmd.Name, ExpectedID: cmd.CommandID, ExpectedRev: cmd.Revision})
}

func (c *CommandsRPC) sendVersioned(ctx context.Context, verb commandVerb, request commandsrpc.DashboardRequest) (bool, error) {
	if request.ExpectedID == 0 {
		return false, nil
	}
	return c.send(ctx, verb, request)
}

func (c *CommandsRPC) send(ctx context.Context, verb commandVerb, request commandsrpc.DashboardRequest) (bool, error) {
	_, err := bus.RequestJSONTimeout[commandsrpc.DashboardReply](ctx, c.nc, c.prefix+string(verb), request, commandsRPCTimeout)
	var refusal bus.RPCReplyError
	if errors.As(err, &refusal) && refusal.Code == rpc.CodeConflict {
		return false, nil
	}
	return err == nil, err
}

func commandRequest(userID string, cmd projection.Command) commandsrpc.DashboardRequest {
	return commandsrpc.DashboardRequest{
		ExpectedID:       cmd.CommandID,
		ExpectedRev:      cmd.Revision,
		UserID:           userID,
		Name:             cmd.Name,
		Aliases:          cmd.Aliases,
		Response:         cmd.Response,
		IsActive:         cmd.IsActive,
		StreamOnlineOnly: cmd.StreamOnlineOnly,
		Perm:             cmd.Perm,
		Cooldown:         cmd.Cooldown,
		UserCooldown:     cmd.UserCooldown,
		AllowedUserID:    cmd.AllowedUserID,
		BumpCounter:      cmd.BumpCounter,
	}
}
