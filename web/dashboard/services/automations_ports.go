// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/internal/domain/rpc/projection"
)

type flowBackend struct{ s *Services }

func (b flowBackend) FlowCommands(ctx context.Context, userID twitchID) ([]projection.CommandView, error) {
	return b.s.ListCommands(ctx, userID)
}

func (b flowBackend) FlowCommandUpsert(ctx context.Context, userID twitchID, in CommandInput, originalName string) (projection.CommandView, error) {
	return b.s.UpsertCommand(ctx, userID, in, originalName)
}

func (b flowBackend) FlowCommandDelete(ctx context.Context, userID twitchID, row projection.CommandView) error {
	return b.s.DeleteCommand(ctx, userID, row)
}

func (b flowBackend) FlowModulesForEditing(ctx context.Context, userID string) ([]projection.ModuleView, error) {
	return b.s.ListModulesForEditing(ctx, userID)
}

func (b flowBackend) FlowModules(ctx context.Context, userID string) ([]projection.ModuleView, error) {
	return b.s.ListModules(ctx, userID)
}

func (b flowBackend) FlowModulePatch(ctx context.Context, patch ModulePatch) (bool, error) {
	result, err := b.s.PatchModule(ctx, patch)
	return result.Conflict, err
}

func (b flowBackend) FlowModuleSetEnabled(ctx context.Context, userID, moduleID string, enabled bool) error {
	_, err := b.s.SetModuleEnabled(ctx, userID, moduleID, enabled)
	return err
}

func (b flowBackend) FlowRewardsManageable(ctx context.Context, userID string) (rewards []manage.Reward, unavailable bool, err error) {
	reply, err := b.s.CallReward(ctx, rewardList, manage.RewardRequest{BroadcasterID: userID})
	if err != nil {
		return nil, false, err
	}
	return reply.Rewards, reply.MissingScope || reply.Error != "", nil
}
