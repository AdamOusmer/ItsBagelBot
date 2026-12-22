// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"context"

	"ItsBagelBot/internal/domain/rpc/manage"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/services"
)

const rewardPrompt = "Type a song: a name like Never Gonna Give You Up, \"artist - song\", or paste a Spotify link"

type rewardSave struct {
	draft      services.RewardCore
	existingID string
}

func rewardWire(draft services.RewardCore, id string) manage.Reward {
	return manage.Reward{
		ID:                    id,
		Title:                 draft.Title,
		Cost:                  draft.Cost,
		Prompt:                rewardPrompt,
		BackgroundColor:       draft.Color,
		IsEnabled:             true,
		IsUserInputRequired:   true,
		MaxPerStream:          1,
		MaxPerUserPerStream:   1,
		GlobalCooldownEnabled: draft.Cooldown > 0,
		GlobalCooldownSeconds: draft.Cooldown,
	}
}

func mirrorReward(reply manage.Reward, draft services.RewardCore, existingID string) Reward {
	mirrored := Reward{RewardID: reply.ID, Title: reply.Title, Cost: float64(reply.Cost), Color: reply.BackgroundColor}
	if mirrored.RewardID == "" {
		mirrored.RewardID = existingID
	}
	if mirrored.Color == "" {
		mirrored.Color = draft.Color
	}
	if reply.GlobalCooldownEnabled {
		mirrored.Cooldown = float64(reply.GlobalCooldownSeconds)
	}
	return mirrored
}

type rewardCaller interface {
	SongqueueRewardCall(ctx context.Context, verb string, request manage.RewardRequest) (manage.RewardReply, error)
	SongqueueEnsureOptionalEventSub(ctx context.Context, broadcasterID string) error
}

func rewardRefusal(reply manage.RewardReply) (Result, bool, error) {
	switch {
	case reply.MissingScope:
		return Result{MissingScope: true}, true, nil
	case reply.NotAffiliate:
		return Result{NotAffiliate: true}, true, nil
	case reply.Code == rpc.CodeConflict:
		return Result{DuplicateTitle: true}, true, nil
	case reply.Error != "":
		return Result{}, true, rpc.Refusal(reply.Error, reply.Code)
	}
	return Result{}, false, nil
}

type rewardFlow struct {
	backend rewardCaller
	userID  string
}

func (f rewardFlow) keepLimits(ctx context.Context, wire *manage.Reward) (Result, bool, error) {
	if wire.ID == "" {
		return Result{}, false, nil
	}
	reply, err := f.backend.SongqueueRewardCall(ctx, "list", manage.RewardRequest{BroadcasterID: f.userID})
	if err != nil {
		return Result{}, true, err
	}
	services.KeepTwitchLimits(wire, reply.Rewards)
	return rewardRefusal(reply)
}

func (f rewardFlow) save(ctx context.Context, save rewardSave, persist func(Reward) error) (Result, error) {
	backend, userID := f.backend, f.userID
	verb := "create"
	request := manage.RewardRequest{BroadcasterID: userID}
	if save.existingID != "" {
		verb, request.RewardID = "update", save.existingID
	}
	wire := rewardWire(save.draft, save.existingID)
	if refused, isRefusal, err := f.keepLimits(ctx, &wire); isRefusal {
		return refused, err
	}
	request.Reward = &wire
	reply, err := backend.SongqueueRewardCall(ctx, verb, request)
	if err != nil {
		return Result{}, err
	}
	if refused, isRefusal, err := rewardRefusal(reply); isRefusal {
		return refused, err
	}
	if reply.Reward == nil {
		return Result{Error: verb + " failed"}, nil
	}
	if err := persist(mirrorReward(*reply.Reward, save.draft, save.existingID)); err != nil {
		return Result{}, err
	}
	return f.subscribe(ctx, save)
}

func (f rewardFlow) subscribe(ctx context.Context, save rewardSave) (Result, error) {
	if save.existingID != "" {
		return succeeded, nil
	}
	if err := f.backend.SongqueueEnsureOptionalEventSub(ctx, f.userID); err != nil {
		return Result{}, err
	}
	return succeeded, nil
}

func (f rewardFlow) remove(ctx context.Context, rewardID string) (Result, error) {
	reply, err := f.backend.SongqueueRewardCall(ctx, "delete", manage.RewardRequest{BroadcasterID: f.userID, RewardID: rewardID})
	if err != nil {
		return Result{}, err
	}
	switch {
	case reply.MissingScope:
		return Result{MissingScope: true}, nil
	case reply.Code == rpc.CodeNotFound:
		return succeeded, nil
	case reply.Error != "":
		return Result{}, rpc.Refusal(reply.Error, reply.Code)
	}
	return succeeded, nil
}
