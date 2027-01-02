// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"

	domainrpc "ItsBagelBot/internal/domain/rpc"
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

func onLight(deviceID string) func(GoveeBinding) bool {
	return func(saved GoveeBinding) bool { return saved.Device == deviceID }
}

func groupOf(id RewardID) func(GoveeGroup) bool {
	return func(saved GoveeGroup) bool { return saved.RewardID == string(id) }
}

func (g *GoveeStore) SaveReward(ctx context.Context, device gossiprpc.GoveeDevice, linked RewardID, draft RewardDraft) (*RewardFailure, error) {
	view, err := g.stored(ctx)
	if err != nil {
		return nil, err
	}
	existing := ""
	if at := slices.IndexFunc(view.Bindings, onLight(device.Device)); at >= 0 {
		existing = view.Bindings[at].RewardID
	}
	if linked != "" && string(linked) != existing {
		return &RewardFailure{Code: domainrpc.CodeNotFound}, nil
	}
	return g.svc.SaveRewardFlow(ctx, g.userID, draft.save(existing), func(reward MirroredReward) error {
		bound := GoveeBinding{GoveeRewardBinding: draft.binding(reward), Device: device.Device, SKU: device.SKU, DeviceName: device.Name}
		return g.editConfig(ctx, func(v *GoveeView) {
			v.Bindings = append(slices.DeleteFunc(v.Bindings, onLight(device.Device)), bound)
		})
	})
}

func (g *GoveeStore) SaveGroup(ctx context.Context, group GoveeGroupInput, draft RewardDraft) (*RewardFailure, error) {
	view, err := g.stored(ctx)
	if err != nil {
		return nil, err
	}
	if group.RewardID != "" && !slices.ContainsFunc(view.Groups, groupOf(RewardID(group.RewardID))) {
		return &RewardFailure{Code: domainrpc.CodeNotFound}, nil
	}
	return g.svc.SaveRewardFlow(ctx, g.userID, draft.save(group.RewardID), func(reward MirroredReward) error {
		next := GoveeGroup{GoveeRewardBinding: draft.binding(reward), Name: group.Name, Lights: group.Lights}
		return g.editConfig(ctx, func(v *GoveeView) { v.Groups = replaceGroup(v.Groups, group.RewardID, next) })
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
	view, err := g.stored(ctx)
	if err != nil {
		return nil, err
	}
	id := RewardID(rewardID)
	if !slices.ContainsFunc(view.Groups, groupOf(id)) {
		return nil, nil
	}
	return g.deleteThenEdit(ctx, id, func(v *GoveeView) { v.Groups = slices.DeleteFunc(v.Groups, groupOf(id)) })
}

func (g *GoveeStore) DeleteReward(ctx context.Context, deviceID string, linked *RewardID) (*RewardFailure, error) {
	view, err := g.stored(ctx)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(view.Bindings, onLight(deviceID))
	if at < 0 {
		return nil, nil
	}
	existing := RewardID(view.Bindings[at].RewardID)
	if linked != nil && *linked != existing {
		return &RewardFailure{Code: domainrpc.CodeNotFound}, nil
	}
	return g.deleteThenEdit(ctx, existing, func(v *GoveeView) {
		v.Bindings = slices.DeleteFunc(v.Bindings, func(saved GoveeBinding) bool {
			return saved.Device == deviceID && saved.RewardID == string(existing)
		})
	})
}

func (g *GoveeStore) deleteThenEdit(ctx context.Context, id RewardID, edit func(*GoveeView)) (*RewardFailure, error) {
	if id != "" {
		if failure, err := g.svc.DeleteRemoteReward(ctx, g.userID, id); err != nil || failure != nil {
			return failure, err
		}
	}
	return nil, g.editConfig(ctx, edit)
}
