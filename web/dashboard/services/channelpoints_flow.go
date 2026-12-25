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

const (
	createdOnSave = "created-on-save"
	rewardShared  = "reward_shared"
)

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
	Warnings   []string
	titleInUse bool
}

var rewardTitleInUse = &RewardFailure{DuplicateTitle: true}

func triggerParams(definition automation.Definition) map[string]any {
	params := map[string]any{}
	_ = codec.Unmarshal(definition.Trigger.Params, &params)
	return params
}

func triggerRewardID(definition automation.Definition) string {
	return JSString(triggerParams(definition)["reward_id"])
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

func linksReward(definition automation.Definition, id RewardID) bool {
	if _, created := ManagedRewardOf(definition); created || id == "" {
		return false
	}
	return definition.Trigger.Type == domain.TriggerReward && triggerRewardID(definition) == string(id)
}

func (s *Services) keepCreatedReward(ctx context.Context, owner RewardOwner, stored, sent automation.Definition) (automation.Definition, error) {
	reward, _ := ManagedRewardOf(stored)
	id := existingRewardID(reward)
	if !linksReward(sent, id) {
		return sent, nil
	}
	own, err := s.ownRewardID(ctx, owner, id)
	if err != nil || own != id {
		return sent, err
	}
	created, err := s.RefreshManagedReward(ctx, owner.UserID, stored)
	if err != nil {
		return sent, err
	}
	params := triggerParams(created)
	if chosen := JSString(triggerParams(sent)["on_redeem"]); chosen != "" {
		params["on_redeem"] = chosen
	}
	encoded, err := codec.Marshal(params)
	sent.Trigger.Params = encoded
	return sent, err
}

func sameTitle(left, right string) bool {
	return strings.ToLower(importer.TrimJS(left)) == strings.ToLower(importer.TrimJS(right))
}

func titledRewardID(rewards []manage.Reward, title string) RewardID {
	for _, listed := range rewards {
		if listed.ID != "" && sameTitle(listed.Title, title) {
			return RewardID(listed.ID)
		}
	}
	return ""
}

func (s *Services) adoptableID(ctx context.Context, owner RewardOwner, reward ManagedReward) (RewardID, *RewardFailure, error) {
	if known := existingRewardID(reward); known != "" {
		return known, nil, nil
	}
	reply, err := s.CallReward(ctx, rewardList, manage.RewardRequest{BroadcasterID: owner.UserID})
	if err != nil {
		return "", nil, err
	}
	titled := titledRewardID(reply.Rewards, reward.Title)
	own, err := s.ownRewardID(ctx, owner, titled)
	if err != nil || own == titled {
		return own, nil, err
	}
	return "", rewardTitleInUse, nil
}

func (s *Services) pushReward(ctx context.Context, owner RewardOwner, reward ManagedReward, enabled bool) (*RewardFailure, MirroredReward, error) {
	id, failure, err := s.adoptableID(ctx, owner, reward)
	if err != nil || failure != nil {
		return failure, MirroredReward{}, err
	}
	var mirrored MirroredReward
	save := RewardSave{
		Draft:      RewardSaveDraft{Title: reward.Title, Cost: reward.Cost, Color: reward.Color, Cooldown: reward.Cooldown},
		Prompt:     reward.Title,
		ExistingID: id,
		Flags:      RewardFlags{Shown: &enabled, SkipUserInput: !reward.InputRequired},
	}
	failure, err = s.SaveRewardFlow(ctx, owner.UserID, save, func(reply MirroredReward) error {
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

func (s *Services) SyncReward(ctx context.Context, owner RewardOwner, definition automation.Definition, enabled bool) (RewardSync, error) {
	reward, managed := ManagedRewardOf(definition)
	if !managed {
		return RewardSync{Definition: definition}, nil
	}
	known := existingRewardID(reward)
	own, err := s.ownRewardID(ctx, owner, known)
	if err != nil {
		return RewardSync{}, err
	}
	if own != known {
		return RewardSync{Definition: definition, Warnings: []string{rewardShared}}, nil
	}
	failure, mirrored, err := s.pushReward(ctx, owner, reward, enabled)
	if err != nil || failure != nil {
		return RewardSync{Failure: rewardFailureReason(failure), titleInUse: failure == rewardTitleInUse}, err
	}
	synced, err := withReward(definition, mirrored)
	return RewardSync{Definition: synced}, err
}

func (s *Services) SetRewardEnabled(ctx context.Context, owner RewardOwner, definition automation.Definition, enabled bool) (RewardSync, error) {
	reward, _ := ManagedRewardOf(definition)
	known := existingRewardID(reward)
	own, err := s.ownRewardID(ctx, owner, known)
	if err != nil || known == "" {
		return RewardSync{}, err
	}
	if own != known {
		return RewardSync{Warnings: []string{rewardShared}}, nil
	}
	failure, err := s.pushVisibility(ctx, owner.UserID, own, enabled)
	return RewardSync{Failure: rewardFailureReason(failure)}, err
}

func (s *Services) DeleteManagedReward(ctx context.Context, owner RewardOwner, definition automation.Definition) (string, error) {
	reward, _ := ManagedRewardOf(definition)
	id, err := s.ownRewardID(ctx, owner, existingRewardID(reward))
	if err != nil || id == "" {
		return "", err
	}
	failure, err := s.DeleteRemoteReward(ctx, owner.UserID, id)
	return rewardFailureReason(failure), err
}

func (s *Services) showsReward(ctx context.Context, owner RewardOwner) (bool, error) {
	if owner.RecipeID == "" {
		return true, nil
	}
	recipe, err := s.AutomationGet(ctx, owner.UserID, owner.RecipeID)
	return recipe != nil && recipe.Enabled, err
}

func (s *Services) SaveManagedReward(ctx context.Context, owner RewardOwner, reward ManagedReward) (MirroredReward, string, error) {
	own, err := s.ownRewardID(ctx, owner, existingRewardID(reward))
	if err != nil {
		return MirroredReward{}, "", err
	}
	shown, err := s.showsReward(ctx, owner)
	if err != nil {
		return MirroredReward{}, "", err
	}
	reward.RewardID = string(own)
	failure, mirrored, err := s.pushReward(ctx, owner, reward, shown)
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
