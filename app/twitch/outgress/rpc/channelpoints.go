// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"time"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	"ItsBagelBot/internal/channelruntime"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/pkg/bus"

	"go.uber.org/zap"
)

const rewardHandleTimeout = 6 * time.Second

type channelPoints struct {
	runtime channelruntime.Reader
	twitch  *twitch.Client
	log     *zap.Logger
}

func SubscribeChannelPoints(cfg SubscriptionConfig, tw *twitch.Client) error {
	nc, prefix, queueGroup, app, log := cfg.NC, cfg.Prefix, cfg.Queue, cfg.App, cfg.Log
	cp := &channelPoints{twitch: tw, log: log, runtime: cfg.Runtime}

	verbs := []struct {
		verb    string
		handler rewardHandler
	}{
		{"channelpoints.list", cp.handleList},
		{"channelpoints.create", cp.handleCreate},
		{"channelpoints.update", cp.handleUpdate},
		{"channelpoints.delete", cp.handleDelete},
	}
	for _, v := range verbs {
		subject := prefix + "." + v.verb
		if err := bus.QueueSubscribeJSONConcurrent[manage.RewardRequest, manage.RewardReply](nc, rpcSubscription(subject, queueGroup), rewardHandleTimeout, app, log, cp.admitted(v.handler)); err != nil {
			return err
		}
	}
	return nil
}

type rewardHandler func(context.Context, manage.RewardRequest) manage.RewardReply

func (cp *channelPoints) admitted(next rewardHandler) rewardHandler {
	return func(ctx context.Context, req manage.RewardRequest) manage.RewardReply {
		if !runtimeAdmitted(ctx, cp.runtime, req.BroadcasterID) {
			return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeForbidden, "channel unavailable")}
		}
		return next(runtimeContext(ctx, cp.runtime, req.BroadcasterID), req)
	}
}

func (cp *channelPoints) handleList(ctx context.Context, req manage.RewardRequest) manage.RewardReply {
	if req.BroadcasterID == "" {
		return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "bad request")}
	}
	rewards, err := cp.twitch.ListCustomRewards(ctx, req.BroadcasterID)
	if err != nil {
		return cp.fail("channelpoints list", req.BroadcasterID, err)
	}
	out := make([]manage.Reward, 0, len(rewards))
	for _, r := range rewards {
		out = append(out, fromTwitch(r))
	}
	return manage.RewardReply{Rewards: out}
}

func (cp *channelPoints) handleCreate(ctx context.Context, req manage.RewardRequest) manage.RewardReply {
	if req.BroadcasterID == "" || req.Reward == nil {
		return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "bad request")}
	}
	created, err := cp.twitch.CreateCustomReward(ctx, req.BroadcasterID, toTwitch(*req.Reward))
	if err != nil {
		return cp.fail("channelpoints create", req.BroadcasterID, err)
	}
	reward := fromTwitch(created)
	return manage.RewardReply{Reward: &reward}
}

func (cp *channelPoints) handleUpdate(ctx context.Context, req manage.RewardRequest) manage.RewardReply {
	if req.BroadcasterID == "" || req.RewardID == "" {
		return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "bad request")}
	}
	if req.IsEnabled != nil && req.Reward == nil {
		return cp.visibility(ctx, req)
	}
	if req.Reward == nil || req.IsEnabled != nil {
		return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "bad request")}
	}
	updated, err := cp.twitch.UpdateCustomReward(ctx, req.BroadcasterID, req.RewardID, toTwitch(*req.Reward))
	if err != nil {
		return cp.fail("channelpoints update", req.BroadcasterID, err)
	}
	reward := fromTwitch(updated)
	return manage.RewardReply{Reward: &reward}
}

func (cp *channelPoints) visibility(ctx context.Context, req manage.RewardRequest) manage.RewardReply {
	err := cp.twitch.PatchCustomReward(ctx, req.BroadcasterID, req.RewardID, twitch.RewardPatch{IsEnabled: req.IsEnabled})
	goneAlready := !*req.IsEnabled && errors.Is(err, twitch.ErrRewardNotFound)
	if err == nil || goneAlready {
		return manage.RewardReply{}
	}
	return cp.fail("channelpoints visibility", req.BroadcasterID, err)
}

func (cp *channelPoints) handleDelete(ctx context.Context, req manage.RewardRequest) manage.RewardReply {
	if req.BroadcasterID == "" || req.RewardID == "" {
		return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeInvalid, "bad request")}
	}
	if err := cp.twitch.DeleteCustomReward(ctx, req.BroadcasterID, req.RewardID); err != nil {
		return cp.fail("channelpoints delete", req.BroadcasterID, err)
	}
	return manage.RewardReply{}
}

func (cp *channelPoints) fail(op, broadcasterID string, err error) manage.RewardReply {
	if errors.Is(err, twitch.ErrMissingScope) || twitch.GrantDead(err) {
		return manage.RewardReply{MissingScope: true, Refusal: domainrpc.Refused(domainrpc.CodeForbidden, "reconnect required")}
	}
	if errors.Is(err, twitch.ErrDuplicateReward) {
		return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeConflict, "duplicate reward title")}
	}
	if errors.Is(err, twitch.ErrNotAffiliate) {
		return manage.RewardReply{NotAffiliate: true, Refusal: domainrpc.Refused(domainrpc.CodeForbidden, "broadcaster not affiliate")}
	}
	cp.log.Warn(op+" failed", zap.String("broadcaster_id", broadcasterID), zap.Error(err))
	return manage.RewardReply{Refusal: domainrpc.Refused(domainrpc.CodeInternal, "twitch request failed")}
}

func toTwitch(r manage.Reward) twitch.CustomReward {
	return twitch.CustomReward{
		ID:                         r.ID,
		Title:                      r.Title,
		Cost:                       r.Cost,
		Prompt:                     r.Prompt,
		IsEnabled:                  r.IsEnabled,
		IsPaused:                   r.IsPaused,
		BackgroundColor:            r.BackgroundColor,
		IsUserInputRequired:        r.IsUserInputRequired,
		ShouldSkipQueue:            r.ShouldSkipQueue,
		MaxPerStreamEnabled:        r.MaxPerStreamEnabled,
		MaxPerStream:               r.MaxPerStream,
		MaxPerUserPerStreamEnabled: r.MaxPerUserPerStreamEnabled,
		MaxPerUserPerStream:        r.MaxPerUserPerStream,
		GlobalCooldownEnabled:      r.GlobalCooldownEnabled,
		GlobalCooldownSeconds:      r.GlobalCooldownSeconds,
	}
}

func fromTwitch(r twitch.CustomReward) manage.Reward {
	return manage.Reward{
		ID:                         r.ID,
		Title:                      r.Title,
		Cost:                       r.Cost,
		Prompt:                     r.Prompt,
		IsEnabled:                  r.IsEnabled,
		IsPaused:                   r.IsPaused,
		BackgroundColor:            r.BackgroundColor,
		IsUserInputRequired:        r.IsUserInputRequired,
		ShouldSkipQueue:            r.ShouldSkipQueue,
		MaxPerStreamEnabled:        r.MaxPerStreamEnabled,
		MaxPerStream:               r.MaxPerStream,
		MaxPerUserPerStreamEnabled: r.MaxPerUserPerStreamEnabled,
		MaxPerUserPerStream:        r.MaxPerUserPerStream,
		GlobalCooldownEnabled:      r.GlobalCooldownEnabled,
		GlobalCooldownSeconds:      r.GlobalCooldownSeconds,
	}
}
