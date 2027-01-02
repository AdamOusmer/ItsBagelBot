// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"strconv"

	"go.uber.org/zap"

	"ItsBagelBot/app/db/commands/repository"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/pkg/bus"
)

type dashboardRPC struct {
	repo *repository.Commands
	log  *zap.Logger
}

func SubscribeDashboard(w Wiring, prefix string) error {
	d := &dashboardRPC{repo: w.Commands, log: w.Log}

	if err := bus.ServeForUser[commandsrpc.SetActiveRequest, commandsrpc.SetActiveReply](w.RPCWiring, prefix+".set_active", d.handleSetActive); err != nil {
		return err
	}
	if err := bus.ServeForUser[commandsrpc.MoveRequest](w.RPCWiring, prefix+".move", d.handleMove); err != nil {
		return err
	}
	return bus.ServeVerbs(w.RPCWiring, prefix,
		bus.VerbForUser[commandsrpc.DashboardRequest, commandsrpc.DashboardReply]("list", d.handleList),
		bus.VerbForUser[commandsrpc.DashboardRequest, commandsrpc.DashboardReply]("upsert", d.handleUpsert),
		bus.VerbForUser[commandsrpc.DashboardRequest, commandsrpc.DashboardReply]("restore", d.handleRestore),
		bus.VerbForUser[commandsrpc.DashboardRequest, commandsrpc.DashboardReply]("delete", d.handleDelete),
	)
}

func (d *dashboardRPC) handleList(ctx context.Context, _ commandsrpc.DashboardRequest, id uint64) (commandsrpc.DashboardReply, error) {
	views, err := d.repo.List(ctx, id)
	if err != nil {
		return commandsrpc.DashboardReply{}, err
	}
	return commandsrpc.DashboardReply{Commands: views}, nil
}

func (d *dashboardRPC) handleUpsert(ctx context.Context, req commandsrpc.DashboardRequest, id uint64) (commandsrpc.DashboardReply, error) {
	if req.RestoreUses != 0 {
		return d.handleRestore(ctx, req, id)
	}
	spec, ok := specFromRequest(req)
	if !ok {
		return commandsrpc.DashboardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "invalid allowed_user_id")}, nil
	}
	var err error
	if isRename(req) {
		err = d.repo.Rename(ctx, id, req.OriginalName, spec)
	} else {
		err = d.repo.UpsertContext(ctx, id, spec)
	}
	return commandReply(spec.Result, err)
}

func (d *dashboardRPC) handleSetActive(ctx context.Context, req commandsrpc.SetActiveRequest, id uint64) (commandsrpc.SetActiveReply, error) {
	target := repository.CommandTarget{Name: req.Name, ExpectedID: req.ExpectedID, ExpectedRev: req.ExpectedRev}
	row, err := d.repo.SetActive(ctx, id, target, req.IsActive)
	if errors.Is(err, repository.ErrCommandConflict) {
		return commandsrpc.SetActiveReply{Refusal: domainrpc.Refused(domainrpc.CodeConflict, err.Error())}, nil
	}
	if err != nil {
		return commandsrpc.SetActiveReply{}, err
	}
	if row == nil {
		return commandsrpc.SetActiveReply{Refusal: domainrpc.Refused(domainrpc.CodeNotFound, "command not found")}, nil
	}
	return commandsrpc.SetActiveReply{Command: *row}, nil
}

func (d *dashboardRPC) handleRestore(ctx context.Context, req commandsrpc.DashboardRequest, id uint64) (commandsrpc.DashboardReply, error) {
	spec, ok := specFromRequest(req)
	if !ok || req.RestoreUses < 0 {
		return commandsrpc.DashboardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "invalid restore")}, nil
	}
	restored, err := d.repo.Restore(ctx, id, spec, req.RestoreUses)
	if err != nil {
		return commandsrpc.DashboardReply{}, err
	}
	if !restored {
		return commandsrpc.DashboardReply{Refusal: domainrpc.Refused(domainrpc.CodeConflict, "command already exists")}, nil
	}
	return commandsrpc.DashboardReply{Restored: true, Command: spec.Result}, nil
}

func isRename(req commandsrpc.DashboardRequest) bool {
	return req.OriginalName != "" && req.OriginalName != req.Name
}

func specFromRequest(req commandsrpc.DashboardRequest) (repository.CommandSpec, bool) {
	allowedUserID, ok := parseAllowedUserID(req.AllowedUserID)
	return repository.CommandSpec{
		Result:     new(repository.CommandView),
		ExpectedID: req.ExpectedID, ExpectedRev: req.ExpectedRev,
		Name:             req.Name,
		Aliases:          req.Aliases,
		Response:         req.Response,
		IsActive:         req.IsActive,
		StreamOnlineOnly: req.StreamOnlineOnly,
		Perm:             req.Perm,
		Cooldown:         req.Cooldown,
		UserCooldown:     req.UserCooldown,
		AllowedUserID:    allowedUserID,
		BumpCounter:      req.BumpCounter,
	}, ok
}

func parseAllowedUserID(raw string) (uint64, bool) {
	if raw == "" {
		return 0, true
	}
	parsed, err := strconv.ParseUint(raw, 10, 64)
	return parsed, err == nil
}

func (d *dashboardRPC) handleDelete(ctx context.Context, req commandsrpc.DashboardRequest, id uint64) (commandsrpc.DashboardReply, error) {
	target := repository.CommandTarget{Name: req.Name, ExpectedID: req.ExpectedID, ExpectedRev: req.ExpectedRev}
	return commandReply(nil, d.repo.DeleteCommand(ctx, id, target))
}

func commandReply(row *repository.CommandView, err error) (commandsrpc.DashboardReply, error) {
	if errors.Is(err, repository.ErrCommandConflict) {
		return commandsrpc.DashboardReply{Refusal: domainrpc.Refused(domainrpc.CodeConflict, err.Error())}, nil
	}
	if err != nil {
		return commandsrpc.DashboardReply{}, err
	}
	return commandsrpc.DashboardReply{Command: row}, nil
}

func (d *dashboardRPC) handleMove(ctx context.Context, req commandsrpc.MoveRequest, id uint64) (commandsrpc.MoveReply, error) {
	spec, ok := specFromRequest(req.Command)
	if !ok {
		return commandsrpc.MoveReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "invalid command")}, nil
	}
	reply, err := d.repo.Move(ctx, id, spec, req.Change)
	if errors.Is(err, repository.ErrCommandConflict) {
		return commandsrpc.MoveReply{Rejected: domainrpc.CodeConflict}, nil
	}
	return reply, err
}
