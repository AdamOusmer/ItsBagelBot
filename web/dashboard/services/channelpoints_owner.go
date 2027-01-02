// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"

	domain "ItsBagelBot/internal/domain/automation"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
)

type RewardOwner struct {
	UserID   string
	RecipeID string
}

func pageRewardIDs(rows []contract.ModuleView) ([]string, error) {
	points, err := editableRewards(rows)
	ids := []string{}
	for _, reward := range points.Rewards {
		ids = append(ids, reward.ID)
	}
	configs := ModuleBlobFromRows(rows, catalog.ModGovee).Configs
	lights := GoveeView{Bindings: readBindings(configs), Groups: readGroups(configs)}
	for _, binding := range lights.linked() {
		ids = append(ids, binding.RewardID)
	}
	songs := asObject(ModuleBlobFromRows(rows, catalog.ModSongqueue).Configs["redeem"])
	line := ModuleBlobFromRows(rows, catalog.ModQueue).Configs
	return append(ids, asText(songs["rewardId"]), asText(line["rewardId"])), err
}

func (s *Services) rewardUsedElsewhere(ctx context.Context, owner RewardOwner, id RewardID) (bool, error) {
	var (
		pages   []contract.ModuleView
		recipes []domain.Automation
	)
	err := inParallel(
		func() (err error) { pages, err = s.ListModulesForEditing(ctx, owner.UserID); return },
		func() (err error) { recipes, err = s.loadAutomations(ctx, owner.UserID); return },
	)
	if err != nil {
		return false, err
	}
	used, err := pageRewardIDs(pages)
	for _, recipe := range recipes {
		if recipe.ID != owner.RecipeID {
			used = append(used, triggerRewardID(recipe.Definition))
		}
	}
	return slices.Contains(used, string(id)), err
}

func (s *Services) ownRewardID(ctx context.Context, owner RewardOwner, id RewardID) (RewardID, error) {
	if id == "" {
		return "", nil
	}
	elsewhere, err := s.rewardUsedElsewhere(ctx, owner, id)
	if err != nil || elsewhere {
		return "", err
	}
	return id, nil
}
