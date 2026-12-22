// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

func (d RewardDraft) save(existing string) RewardSave {
	draft := RewardSaveDraft{Title: d.Title, Cost: float64(d.Cost), Color: d.Color, Cooldown: float64(d.Cooldown)}
	return RewardSave{Draft: draft, Prompt: goveePrompt, ExistingID: RewardID(existing)}
}

func (d RewardDraft) binding(reward MirroredReward) GoveeRewardBinding {
	mirrored := GoveeReward{RewardID: reward.RewardID, Title: reward.Title, Cost: reward.Cost, Color: reward.Color, Cooldown: reward.Cooldown}
	return GoveeRewardBinding{OnRedeem: d.OnRedeem, RewardID: reward.RewardID, Reward: &mirrored, AllowOffline: d.AllowOffline, AllowOff: d.AllowOff, ReplyMessage: d.ReplyMessage}
}

func (b *GoveeRewardBinding) refresh(live LiveRewards) {
	stored := MirroredReward{RewardID: b.RewardID}
	if b.Reward != nil {
		stored.Color = b.Reward.Color
	}
	if remote, ok := live.mirror(stored); ok {
		reward := GoveeReward(remote)
		b.Reward = &reward
	}
}

func (v GoveeView) linked() []*GoveeRewardBinding {
	linked := make([]*GoveeRewardBinding, 0, len(v.Bindings)+len(v.Groups))
	for i := range v.Bindings {
		linked = append(linked, &v.Bindings[i].GoveeRewardBinding)
	}
	for i := range v.Groups {
		linked = append(linked, &v.Groups[i].GoveeRewardBinding)
	}
	return linked
}

func (g *GoveeStore) ReadLive(ctx context.Context) (GoveeView, error) {
	view, err := g.Read(ctx)
	linked := view.linked()
	if err != nil || len(linked) == 0 {
		return view, err
	}
	live := g.svc.LiveRewards(ctx, g.userID)
	for _, binding := range linked {
		binding.refresh(live)
	}
	return view, nil
}

func (g *GoveeStore) SaveReward(ctx context.Context, device gossiprpc.GoveeDevice, draft RewardDraft) (*RewardFailure, error) {
	view, err := g.Read(ctx)
	if err != nil {
		return nil, err
	}
	existing := ""
	kept := []GoveeBinding{}
	for _, binding := range view.Bindings {
		if binding.Device == device.Device {
			existing = binding.RewardID
			continue
		}
		kept = append(kept, binding)
	}
	return g.svc.SaveRewardFlow(ctx, g.userID, draft.save(existing), func(reward MirroredReward) error {
		bound := GoveeBinding{GoveeRewardBinding: draft.binding(reward), Device: device.Device, SKU: device.SKU, DeviceName: device.Name}
		view.Bindings = append(kept, bound)
		return g.writeConfig(ctx, view)
	})
}

func (g *GoveeStore) SaveGroup(ctx context.Context, group GoveeGroupInput, draft RewardDraft) (*RewardFailure, error) {
	view, err := g.Read(ctx)
	if err != nil {
		return nil, err
	}
	existing := ""
	for _, saved := range view.Groups {
		if saved.RewardID == group.RewardID {
			existing = saved.RewardID
		}
	}
	return g.svc.SaveRewardFlow(ctx, g.userID, draft.save(existing), func(reward MirroredReward) error {
		next := GoveeGroup{GoveeRewardBinding: draft.binding(reward), Name: group.Name, Lights: group.Lights}
		view.Groups = replaceGroup(view.Groups, existing, next)
		return g.writeConfig(ctx, view)
	})
}

func replaceGroup(groups []GoveeGroup, existing string, next GoveeGroup) []GoveeGroup {
	for i, saved := range groups {
		if existing != "" && saved.RewardID == existing {
			groups[i] = next
			return groups
		}
	}
	return append(groups, next)
}

func (g *GoveeStore) DeleteGroup(ctx context.Context, rewardID string) (*RewardFailure, error) {
	view, err := g.Read(ctx)
	if err != nil {
		return nil, err
	}
	kept := []GoveeGroup{}
	for _, saved := range view.Groups {
		if saved.RewardID != rewardID {
			kept = append(kept, saved)
		}
	}
	if len(kept) == len(view.Groups) {
		return nil, nil
	}
	return g.deleteThenWrite(ctx, view, rewardID, func(v *GoveeView) { v.Groups = kept })
}

func (g *GoveeStore) DeleteReward(ctx context.Context, deviceID string) (*RewardFailure, error) {
	view, err := g.Read(ctx)
	if err != nil {
		return nil, err
	}
	kept, rewardID, found := []GoveeBinding{}, "", false
	for _, binding := range view.Bindings {
		if binding.Device == deviceID {
			rewardID, found = binding.RewardID, true
			continue
		}
		kept = append(kept, binding)
	}
	if !found {
		return nil, nil
	}
	return g.deleteThenWrite(ctx, view, rewardID, func(v *GoveeView) { v.Bindings = kept })
}

func (g *GoveeStore) deleteThenWrite(ctx context.Context, view GoveeView, rewardID string, apply func(*GoveeView)) (*RewardFailure, error) {
	if rewardID != "" {
		if failure, err := g.svc.DeleteRemoteReward(ctx, g.userID, RewardID(rewardID)); err != nil || failure != nil {
			return failure, err
		}
	}
	apply(&view)
	return nil, g.writeConfig(ctx, view)
}
