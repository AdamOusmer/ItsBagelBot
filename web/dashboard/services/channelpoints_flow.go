// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"math"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/rpc/manage"
	"ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"
)

const createdOnSave = "created-on-save"

type DraftJSON string

type ManagedReward struct {
	RewardID      string  `json:"rewardId"`
	Title         string  `json:"title"`
	Cost          float64 `json:"cost"`
	Color         string  `json:"color"`
	Cooldown      float64 `json:"cooldown"`
	InputRequired bool    `json:"inputRequired"`
}

type RewardSync struct {
	Definition automation.Definition
	Failure    string
}

func triggerParams(definition automation.Definition) map[string]any {
	params := map[string]any{}
	_ = codec.Unmarshal(definition.Trigger.Params, &params)
	return params
}

func paramNumber(params map[string]any, key string, missing float64) float64 {
	value, ok := params[key]
	if !ok {
		return missing
	}
	return JSNumber(value)
}

func ManagedRewardOf(definition automation.Definition) (ManagedReward, bool) {
	if definition.Trigger.Type != domain.TriggerReward {
		return ManagedReward{}, false
	}
	params := triggerParams(definition)
	title, _ := params["title"].(string)
	if title == "" {
		return ManagedReward{}, false
	}
	cooldown := 0.0
	if params["cooldown_s"] != nil {
		cooldown = JSNumber(params["cooldown_s"])
	}
	return ManagedReward{
		RewardID: JSString(params["reward_id"]), Title: title, Cost: paramNumber(params, "cost", math.NaN()),
		Color: JSString(params["color"]), Cooldown: cooldown, InputRequired: params["input_required"] == true,
	}, true
}

func existingRewardID(reward ManagedReward) RewardID {
	if automation.IsSetupValue(reward.RewardID) {
		return ""
	}
	return RewardID(reward.RewardID)
}

func withReward(definition automation.Definition, mirrored MirroredReward) (automation.Definition, error) {
	params := triggerParams(definition)
	params["reward_id"], params["title"], params["cost"] = mirrored.RewardID, mirrored.Title, mirrored.Cost
	params["color"], params["cooldown_s"] = mirrored.Color, mirrored.Cooldown
	encoded, err := codec.Marshal(params)
	definition.Trigger.Params = encoded
	return definition, err
}

func sameTitle(left, right string) bool {
	return strings.ToLower(importer.TrimJS(left)) == strings.ToLower(importer.TrimJS(right))
}

func (s *Services) adoptableID(ctx context.Context, userID string, reward ManagedReward) (RewardID, error) {
	if known := existingRewardID(reward); known != "" {
		return known, nil
	}
	reply, err := s.CallReward(ctx, rewardList, manage.RewardRequest{BroadcasterID: userID})
	if err != nil {
		return "", err
	}
	for _, listed := range reply.Rewards {
		if listed.ID != "" && sameTitle(listed.Title, reward.Title) {
			return RewardID(listed.ID), nil
		}
	}
	return "", nil
}

func (s *Services) pushReward(ctx context.Context, userID string, reward ManagedReward, enabled bool) (*RewardFailure, MirroredReward, error) {
	id, err := s.adoptableID(ctx, userID, reward)
	if err != nil {
		return nil, MirroredReward{}, err
	}
	var mirrored MirroredReward
	save := RewardSave{
		Draft:      RewardSaveDraft{Title: reward.Title, Cost: reward.Cost, Color: reward.Color, Cooldown: reward.Cooldown},
		Prompt:     reward.Title,
		ExistingID: id,
		Flags:      RewardFlags{Disabled: !enabled, SkipUserInput: !reward.InputRequired},
	}
	failure, err := s.SaveRewardFlow(ctx, userID, save, func(reply MirroredReward) error {
		mirrored = reply
		return nil
	})
	return failure, mirrored, err
}

func rewardFailureReason(failure *RewardFailure) string {
	if failure == nil {
		return ""
	}
	return failure.Reason()
}

func (s *Services) SyncReward(ctx context.Context, userID string, definition automation.Definition, enabled bool) (RewardSync, error) {
	reward, managed := ManagedRewardOf(definition)
	if !managed {
		return RewardSync{Definition: definition}, nil
	}
	failure, mirrored, err := s.pushReward(ctx, userID, reward, enabled)
	if err != nil || failure != nil {
		return RewardSync{Failure: rewardFailureReason(failure)}, err
	}
	synced, err := withReward(definition, mirrored)
	return RewardSync{Definition: synced}, err
}

func (s *Services) SetRewardEnabled(ctx context.Context, userID string, definition automation.Definition, enabled bool) (string, error) {
	reward, managed := ManagedRewardOf(definition)
	if !managed || existingRewardID(reward) == "" {
		return "", nil
	}
	failure, err := s.pushVisibility(ctx, userID, RewardID(reward.RewardID), enabled)
	return rewardFailureReason(failure), err
}

func (s *Services) DeleteManagedReward(ctx context.Context, userID string, definition automation.Definition) (string, error) {
	reward, managed := ManagedRewardOf(definition)
	if !managed || existingRewardID(reward) == "" {
		return "", nil
	}
	failure, err := s.DeleteRemoteReward(ctx, userID, RewardID(reward.RewardID))
	return rewardFailureReason(failure), err
}

func (s *Services) SaveManagedReward(ctx context.Context, userID string, reward ManagedReward) (MirroredReward, string, error) {
	failure, mirrored, err := s.pushReward(ctx, userID, reward, true)
	return mirrored, rewardFailureReason(failure), err
}

func parseDraftObject(text DraftJSON) (map[string]any, bool) {
	var body map[string]any
	if err := codec.Unmarshal([]byte(text), &body); err != nil || body == nil {
		return nil, false
	}
	return body, true
}

func validRewardColor(color string) bool { return color == "" || IsHexColor(color) }

func validRewardTiming(reward ManagedReward) bool {
	return IsValidRewardCost(reward.Cost) && WholeBetween(reward.Cooldown, 0, RewardCooldownMax)
}

func validRewardFields(reward ManagedReward) bool {
	if !IsValidRewardTitle(reward.Title) {
		return false
	}
	return validRewardTiming(reward) && validRewardColor(reward.Color)
}

func ParseRewardDraft(text DraftJSON) (ManagedReward, bool) {
	body, ok := parseDraftObject(text)
	if !ok {
		return ManagedReward{}, false
	}
	title, _ := body["title"].(string)
	color, _ := body["color"].(string)
	rewardID, _ := body["rewardId"].(string)
	cooldown := 0.0
	if body["cooldown"] != nil {
		cooldown = JSNumber(body["cooldown"])
	}
	reward := ManagedReward{
		RewardID: rewardID, Title: importer.TrimJS(title), Cost: paramNumber(body, "cost", math.NaN()), Color: color,
		Cooldown: cooldown, InputRequired: body["inputRequired"] == true,
	}
	return reward, validRewardFields(reward)
}

func GapsBeforeSync(definition automation.Definition) ([]automation.Issue, error) {
	reward, managed := ManagedRewardOf(definition)
	if !managed || existingRewardID(reward) != "" {
		return automation.SetupGaps(definition), nil
	}
	params := triggerParams(definition)
	params["reward_id"] = createdOnSave
	encoded, err := codec.Marshal(params)
	definition.Trigger.Params = encoded
	return automation.SetupGaps(definition), err
}
