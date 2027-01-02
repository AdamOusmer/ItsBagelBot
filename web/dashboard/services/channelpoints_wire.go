// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/internal/domain/rpc/manage"

	"ItsBagelBot/web/console/platform/rpc"
)

const rewardTimeout = 8 * time.Second

type (
	RewardID   string
	RewardVerb string
)

const (
	rewardList   RewardVerb = "list"
	rewardCreate RewardVerb = "create"
	rewardUpdate RewardVerb = "update"
	rewardDelete RewardVerb = "delete"
)

type RewardFailure struct {
	MissingScope        bool
	MissingSpotifyScope bool
	DuplicateTitle      bool
	NotAffiliate        bool
	Code                domainrpc.Code
	Error               string
}

type flagRefusal struct {
	key     string
	status  int
	message string
	set     func(RewardFailure) bool
}

var flagRefusals = []flagRefusal{
	{"missingScope", 403, "", func(f RewardFailure) bool { return f.MissingScope }},
	{"missingSpotifyScope", 403, "", func(f RewardFailure) bool { return f.MissingSpotifyScope }},
	{"duplicateTitle", 409, "duplicate_title", func(f RewardFailure) bool { return f.DuplicateTitle }},
	{"notAffiliate", 403, "not_affiliate", func(f RewardFailure) bool { return f.NotAffiliate }},
}

func (f RewardFailure) Refusal() (int, map[string]any) {
	for _, flag := range flagRefusals {
		if !flag.set(f) {
			continue
		}
		body := map[string]any{"ok": false, flag.key: true}
		if flag.message != "" {
			body["error"] = flag.message
		}
		return flag.status, body
	}
	if f.Code == domainrpc.CodeConflict {
		return 409, map[string]any{"ok": false, "code": string(f.Code)}
	}
	if f.Code != "" {
		return 400, map[string]any{"ok": false, "code": string(f.Code)}
	}
	message := f.Error
	if message == "" {
		message = "failed"
	}
	return 400, map[string]any{"ok": false, "error": message}
}

var reasonCodes = []struct {
	reason string
	set    func(RewardFailure) bool
}{
	{"missing_scope", func(f RewardFailure) bool { return f.MissingScope }},
	{"duplicate_title", func(f RewardFailure) bool { return f.DuplicateTitle }},
	{"not_affiliate", func(f RewardFailure) bool { return f.NotAffiliate }},
}

func (f RewardFailure) Reason() string {
	for _, code := range reasonCodes {
		if code.set(f) {
			return code.reason
		}
	}
	if f.Error != "" {
		return f.Error
	}
	return "reward_failed"
}

func (s *Services) CallReward(ctx context.Context, verb RewardVerb, request manage.RewardRequest) (manage.RewardReply, error) {
	return rpc.Reply[manage.RewardReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.OutgressRPC + ".channelpoints." + string(verb), Body: request, Timeout: rewardTimeout})
}

func rewardRequest(userID string, id RewardID, reward *manage.Reward) manage.RewardRequest {
	return manage.RewardRequest{BroadcasterID: userID, RewardID: string(id), Reward: reward}
}

func replyError(refusal domainrpc.Refusal) error {
	if refusal.Error == "" {
		return nil
	}
	return rpc.Refusal(refusal.Error, refusal.Code)
}

func rewardRefusal(reply manage.RewardReply) (*RewardFailure, error) {
	switch {
	case reply.MissingScope:
		return &RewardFailure{MissingScope: true}, nil
	case reply.NotAffiliate:
		return &RewardFailure{NotAffiliate: true}, nil
	case reply.Code == domainrpc.CodeConflict:
		return &RewardFailure{DuplicateTitle: true}, nil
	}
	return nil, replyError(reply.Refusal)
}

func (s *Services) remoteReward(ctx context.Context, verb RewardVerb, request manage.RewardRequest) (manage.Reward, *RewardFailure, error) {
	reply, err := s.CallReward(ctx, verb, request)
	if err != nil {
		return manage.Reward{}, nil, err
	}
	failure, err := rewardRefusal(reply)
	if err != nil || failure != nil {
		return manage.Reward{}, failure, err
	}
	if reply.Reward == nil {
		return manage.Reward{}, &RewardFailure{Error: string(verb) + " failed"}, nil
	}
	return *reply.Reward, nil, nil
}

func toWire(r Reward) *manage.Reward {
	return &manage.Reward{
		ID: r.ID, Title: r.Title, Cost: r.Cost, Prompt: r.Prompt, BackgroundColor: r.BackgroundColor,
		IsEnabled: r.IsEnabled, IsPaused: r.IsPaused, IsUserInputRequired: r.IsUserInputRequired,
		MaxPerStreamEnabled: r.MaxPerStreamEnabled, MaxPerStream: r.MaxPerStream,
		MaxPerUserPerStreamEnabled: r.MaxPerUserPerStreamEnabled, MaxPerUserPerStream: r.MaxPerUserPerStream,
		GlobalCooldownEnabled: r.GlobalCooldownEnabled, GlobalCooldownSeconds: r.GlobalCooldownSeconds,
	}
}

func mergeTwitch(remote manage.Reward, local Reward) Reward {
	merged := local
	if remote.ID != "" {
		merged.ID = remote.ID
	}
	merged.Title, merged.Cost, merged.Prompt, merged.BackgroundColor = remote.Title, remote.Cost, remote.Prompt, remote.BackgroundColor
	merged.IsEnabled, merged.IsPaused, merged.IsUserInputRequired = remote.IsEnabled, remote.IsPaused, remote.IsUserInputRequired
	merged.MaxPerStreamEnabled, merged.MaxPerStream = remote.MaxPerStreamEnabled, remote.MaxPerStream
	merged.MaxPerUserPerStreamEnabled, merged.MaxPerUserPerStream = remote.MaxPerUserPerStreamEnabled, remote.MaxPerUserPerStream
	merged.GlobalCooldownEnabled, merged.GlobalCooldownSeconds = remote.GlobalCooldownEnabled, remote.GlobalCooldownSeconds
	return merged
}

type RewardSaveDraft struct {
	Title    string
	Cost     float64
	Color    string
	Cooldown float64
}

type RewardFlags struct {
	Shown         *bool
	SkipUserInput bool
}

type RewardSave struct {
	Draft      RewardSaveDraft
	Prompt     string
	ExistingID RewardID
	Flags      RewardFlags
}

type MirroredReward struct {
	RewardID string
	Title    string
	Cost     int
	Color    string
	Cooldown int
}

func rewardWire(save RewardSave) *manage.Reward {
	cooldown := 0
	if isFinite(save.Draft.Cooldown) && save.Draft.Cooldown > 0 {
		cooldown = wholeInt(save.Draft.Cooldown)
	}
	return &manage.Reward{
		ID: string(save.ExistingID), Title: save.Draft.Title, Cost: wholeInt(save.Draft.Cost), Prompt: save.Prompt,
		BackgroundColor: save.Draft.Color, IsEnabled: save.Flags.Shown == nil || *save.Flags.Shown, IsUserInputRequired: !save.Flags.SkipUserInput,
		MaxPerStream: 1, MaxPerUserPerStream: 1, GlobalCooldownEnabled: cooldown > 0, GlobalCooldownSeconds: cooldown,
	}
}

func mirrorReward(remote manage.Reward, save RewardSave) MirroredReward {
	mirrored := MirroredReward{RewardID: remote.ID, Title: remote.Title, Cost: remote.Cost, Color: remote.BackgroundColor}
	if mirrored.RewardID == "" {
		mirrored.RewardID = string(save.ExistingID)
	}
	if mirrored.Color == "" {
		mirrored.Color = save.Draft.Color
	}
	if remote.GlobalCooldownEnabled {
		mirrored.Cooldown = remote.GlobalCooldownSeconds
	}
	return mirrored
}

func (s *Services) SaveRewardFlow(ctx context.Context, userID string, save RewardSave, persist func(MirroredReward) error) (*RewardFailure, error) {
	verb := rewardCreate
	if save.ExistingID != "" {
		verb = rewardUpdate
	}
	wire, failure, err := s.linkedRewardWire(ctx, userID, save)
	if err != nil || failure != nil {
		return failure, err
	}
	remote, failure, err := s.remoteReward(ctx, verb, rewardRequest(userID, save.ExistingID, wire))
	if err != nil || failure != nil {
		return failure, err
	}
	if err := persist(mirrorReward(remote, save)); err != nil {
		return nil, err
	}
	if save.ExistingID == "" {
		return nil, s.PublishEventSubEnsureOptional(ctx, userID)
	}
	return nil, nil
}

func (s *Services) DeleteRemoteReward(ctx context.Context, userID string, id RewardID) (*RewardFailure, error) {
	reply, err := s.CallReward(ctx, rewardDelete, rewardRequest(userID, id, nil))
	if err != nil {
		return nil, err
	}
	if reply.MissingScope {
		return &RewardFailure{MissingScope: true}, nil
	}
	if reply.Code == domainrpc.CodeNotFound {
		return nil, nil
	}
	return nil, replyError(reply.Refusal)
}
