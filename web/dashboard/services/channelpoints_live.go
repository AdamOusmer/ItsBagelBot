// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"

	"go.uber.org/zap"

	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/pkg/automation"

	"ItsBagelBot/web/console/platform/rpc"
)

type LiveRewards map[RewardID]manage.Reward

func (s *Services) listRewards(ctx context.Context, userID string) ([]manage.Reward, *RewardFailure, error) {
	reply, err := s.CallReward(ctx, rewardList, rewardRequest(userID, "", nil))
	if err != nil {
		return nil, nil, err
	}
	failure, err := rewardRefusal(reply)
	return reply.Rewards, failure, err
}

func (s *Services) LiveRewards(ctx context.Context, userID string) LiveRewards {
	ctx, cancel := context.WithTimeout(ctx, rpc.ReadTimeout)
	defer cancel()
	rewards, _, err := s.listRewards(ctx, userID)
	if err != nil {
		s.Log.Warn("[channelpoints] twitch rewards unavailable, showing the saved copy", zap.String("user_id", userID), zap.Error(err))
	}
	live := make(LiveRewards, len(rewards))
	for _, reward := range rewards {
		live[RewardID(reward.ID)] = reward
	}
	return live
}

func (l LiveRewards) mirror(stored MirroredReward) (MirroredReward, bool) {
	remote, ok := l[RewardID(stored.RewardID)]
	return mirrorReward(remote, RewardSave{Draft: RewardSaveDraft{Color: stored.Color}}), ok
}

func (s *Services) ReadLiveRewards(ctx context.Context, userID string) (RewardsView, error) {
	view, err := s.ReadRewards(ctx, userID)
	if err != nil || len(view.Rewards) == 0 {
		return view, err
	}
	live := s.LiveRewards(ctx, userID)
	for i, stored := range view.Rewards {
		if remote, ok := live[RewardID(stored.ID)]; ok {
			view.Rewards[i] = mergeTwitch(remote, stored)
		}
	}
	return view, nil
}

func (s *Services) RefreshManagedReward(ctx context.Context, userID string, definition automation.Definition) (automation.Definition, error) {
	reward, managed := ManagedRewardOf(definition)
	if !managed || existingRewardID(reward) == "" {
		return definition, nil
	}
	mirrored, ok := s.LiveRewards(ctx, userID).mirror(MirroredReward{RewardID: reward.RewardID, Color: reward.Color})
	if !ok {
		return definition, nil
	}
	return withReward(definition, mirrored)
}

func KeepTwitchLimits(wire *manage.Reward, rewards []manage.Reward) {
	for _, remote := range rewards {
		if remote.ID != wire.ID {
			continue
		}
		wire.IsEnabled, wire.IsPaused = remote.IsEnabled, remote.IsPaused
		wire.MaxPerStreamEnabled, wire.MaxPerStream = remote.MaxPerStreamEnabled, remote.MaxPerStream
		wire.MaxPerUserPerStreamEnabled, wire.MaxPerUserPerStream = remote.MaxPerUserPerStreamEnabled, remote.MaxPerUserPerStream
	}
}

func (s *Services) linkedRewardWire(ctx context.Context, userID string, save RewardSave) (*manage.Reward, *RewardFailure, error) {
	wire := rewardWire(save)
	if save.ExistingID == "" {
		return wire, nil, nil
	}
	rewards, failure, err := s.listRewards(ctx, userID)
	KeepTwitchLimits(wire, rewards)
	if save.Flags.Shown != nil {
		wire.IsEnabled = *save.Flags.Shown
	}
	return wire, failure, err
}
