// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importflow

import (
	"context"
	"math"

	"ItsBagelBot/internal/domain/rpc/projection"

	"ItsBagelBot/web/console/platform/fabric"
	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

type RPCStore struct {
	Svc *services.Services
}

func (s RPCStore) CommandNames(ctx context.Context, userID UserID) ([]string, error) {
	rows, err := s.Svc.ListCommands(ctx, string(userID))
	var names []string
	for _, command := range rows {
		names = append(names, command.Name)
		names = append(names, command.Aliases...)
	}
	return names, err
}

func (s RPCStore) Modules(ctx context.Context, userID UserID) ([]projection.ModuleView, error) {
	return s.Svc.ListModulesForEditing(ctx, string(userID))
}

func wholeSeconds(seconds float64) bool { return seconds == math.Trunc(seconds) }

func (s RPCStore) UpsertCommand(ctx context.Context, userID UserID, command Command) error {
	if !wholeSeconds(command.Cooldown) || !wholeSeconds(command.UserCooldown) {
		return &rpc.Error{Message: "invalid cooldown", Code: rpc.CodeInvalid}
	}
	input := services.CommandInput{
		Name: command.Name, Aliases: command.Aliases, Response: command.Response, IsActive: command.IsActive,
		StreamOnlineOnly: command.OnlineOnly, Perm: string(command.Perm),
		Cooldown: uint(command.Cooldown), UserCooldown: uint(command.UserCooldown),
	}
	_, err := s.Svc.UpsertCommand(ctx, string(userID), input, "")
	return err
}

func (s RPCStore) AddQuote(ctx context.Context, userID UserID, quote Quote) error {
	_, err := s.Svc.AddQuote(ctx, string(userID), services.QuoteDraft{Text: quote.Text, AddedBy: quote.AddedBy, CreatedAt: quote.CreatedAt})
	return err
}

func (s RPCStore) PatchModule(ctx context.Context, userID UserID, patch ModulePatch) error {
	_, err := s.Svc.PatchOrRefuse(ctx, services.ModulePatch{UserID: string(userID), Name: patch.Name, IsEnabled: true, Partial: patch.Configs, ExpectedRev: &patch.Revision})
	return err
}

func (s RPCStore) RecipeLeftNames(ctx context.Context, userID UserID) (map[string]bool, error) {
	return s.Svc.AutomationTimeLeftNames(ctx, string(userID))
}

func (s RPCStore) Committed(ctx context.Context, userID UserID) {
	s.Svc.Fabric.Invalidate(fabric.FamilyCommands.Key(string(userID)), fabric.FamilyModules.Key(string(userID)))
	s.Svc.EdgePurger.SchedulePurgeChannel(ctx, string(userID))
}
