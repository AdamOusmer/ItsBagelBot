// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

func (d RewardDraft) save(existing string) RewardSave {
	draft := RewardSaveDraft{Title: d.Title, Cost: float64(d.Cost), Color: d.Color, Cooldown: float64(d.Cooldown)}
	return RewardSave{Draft: draft, Prompt: lightPrompt, ExistingID: RewardID(existing)}
}

func (d RewardDraft) binding(reward MirroredReward) LightRewardBinding {
	mirrored := LightReward{RewardID: reward.RewardID, Title: reward.Title, Cost: reward.Cost, Color: reward.Color, Cooldown: reward.Cooldown}
	return LightRewardBinding{OnRedeem: d.OnRedeem, RewardID: reward.RewardID, Reward: &mirrored, AllowOffline: d.AllowOffline, AllowOff: d.AllowOff, ReplyMessage: d.ReplyMessage}
}

func (b *LightRewardBinding) refresh(live LiveRewards) {
	stored := MirroredReward{RewardID: b.RewardID}
	if b.Reward != nil {
		stored.Color = b.Reward.Color
	}
	if remote, ok := live.mirror(stored); ok {
		reward := LightReward(remote)
		b.Reward = &reward
	}
}

func (v LightView) linked() []*LightRewardBinding {
	linked := make([]*LightRewardBinding, 0, len(v.Bindings)+len(v.Groups))
	for i := range v.Bindings {
		linked = append(linked, &v.Bindings[i].LightRewardBinding)
	}
	for i := range v.Groups {
		linked = append(linked, &v.Groups[i].LightRewardBinding)
	}
	return linked
}

func (g *LightStore) ReadLive(ctx context.Context) (LightView, error) {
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

func (g *LightStore) SaveReward(ctx context.Context, device gossiprpc.LightDevice, draft RewardDraft) (*RewardFailure, error) {
	view, err := g.Read(ctx)
	if err != nil {
		return nil, err
	}
	existing := ""
	kept := []LightBinding{}
	for _, binding := range view.Bindings {
		if binding.Device == device.Device {
			existing = binding.RewardID
			continue
		}
		kept = append(kept, binding)
	}
	return g.svc.SaveRewardFlow(ctx, g.userID, draft.save(existing), func(reward MirroredReward) error {
		bound := LightBinding{LightRewardBinding: draft.binding(reward), Device: device.Device, SKU: device.SKU, DeviceName: device.Name}
		view.Bindings = append(kept, bound)
		return g.writeConfig(ctx, view)
	})
}

func (g *LightStore) SaveGroup(ctx context.Context, group LightGroupInput, draft RewardDraft) (*RewardFailure, error) {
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
		next := LightGroup{LightRewardBinding: draft.binding(reward), Name: group.Name, Lights: group.Lights}
		view.Groups = replaceGroup(view.Groups, existing, next)
		return g.writeConfig(ctx, view)
	})
}

func replaceGroup(groups []LightGroup, existing string, next LightGroup) []LightGroup {
	for i, saved := range groups {
		if existing != "" && saved.RewardID == existing {
			groups[i] = next
			return groups
		}
	}
	return append(groups, next)
}

func (g *LightStore) DeleteGroup(ctx context.Context, rewardID string) (*RewardFailure, error) {
	view, err := g.Read(ctx)
	if err != nil {
		return nil, err
	}
	kept := []LightGroup{}
	for _, saved := range view.Groups {
		if saved.RewardID != rewardID {
			kept = append(kept, saved)
		}
	}
	if len(kept) == len(view.Groups) {
		return nil, nil
	}
	return g.deleteThenWrite(ctx, view, rewardID, func(v *LightView) { v.Groups = kept })
}

func (g *LightStore) DeleteReward(ctx context.Context, deviceID string) (*RewardFailure, error) {
	view, err := g.Read(ctx)
	if err != nil {
		return nil, err
	}
	kept, rewardID, found := []LightBinding{}, "", false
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
	return g.deleteThenWrite(ctx, view, rewardID, func(v *LightView) { v.Bindings = kept })
}

func (g *LightStore) deleteThenWrite(ctx context.Context, view LightView, rewardID string, apply func(*LightView)) (*RewardFailure, error) {
	if rewardID != "" {
		if failure, err := g.svc.DeleteRemoteReward(ctx, g.userID, RewardID(rewardID)); err != nil || failure != nil {
			return failure, err
		}
	}
	apply(&view)
	return nil, g.writeConfig(ctx, view)
}
