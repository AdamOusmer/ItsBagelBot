// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.uber.org/zap"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/console/platform/rpc"
)

type (
	RewardAction   string
	RewardOnRedeem string
)

var (
	RewardActions       = []RewardAction{"chat", "speak", "none"}
	RewardOnRedeemModes = []RewardOnRedeem{"fulfill", "cancel", "leave"}
)

type Reward struct {
	ID                         string                      `json:"id"`
	Title                      string                      `json:"title"`
	Cost                       int                         `json:"cost"`
	Prompt                     string                      `json:"prompt"`
	BackgroundColor            string                      `json:"backgroundColor"`
	IsEnabled                  bool                        `json:"isEnabled"`
	IsPaused                   bool                        `json:"isPaused"`
	IsUserInputRequired        bool                        `json:"isUserInputRequired"`
	MaxPerStreamEnabled        bool                        `json:"maxPerStreamEnabled"`
	MaxPerStream               int                         `json:"maxPerStream"`
	MaxPerUserPerStreamEnabled bool                        `json:"maxPerUserPerStreamEnabled"`
	MaxPerUserPerStream        int                         `json:"maxPerUserPerStream"`
	GlobalCooldownEnabled      bool                        `json:"globalCooldownEnabled"`
	GlobalCooldownSeconds      int                         `json:"globalCooldownSeconds"`
	Action                     RewardAction                `json:"action"`
	Message                    string                      `json:"message"`
	OnRedeem                   RewardOnRedeem              `json:"onRedeem"`
	Counter                    string                      `json:"counter"`
	CounterScope               CounterScope                `json:"counterScope"`
	Points                     int                         `json:"points"`
	LiveOnly                   bool                        `json:"liveOnly"`
	Voice                      string                      `json:"voice"`
	Style                      string                      `json:"style"`
	PrefixName                 bool                        `json:"prefixName"`
	Extra                      map[string]codec.RawMessage `json:"-"`
}

type rewardAlias Reward

var knownRewardKeys = map[string]bool{
	"id": true, "title": true, "cost": true, "prompt": true, "backgroundColor": true,
	"isEnabled": true, "isPaused": true, "isUserInputRequired": true,
	"maxPerStreamEnabled": true, "maxPerStream": true,
	"maxPerUserPerStreamEnabled": true, "maxPerUserPerStream": true,
	"globalCooldownEnabled": true, "globalCooldownSeconds": true,
	"action": true, "message": true, "onRedeem": true,
	"counter": true, "counterScope": true, "points": true,
	"liveOnly": true, "voice": true, "style": true, "prefixName": true,
}

func (r *Reward) UnmarshalJSON(data []byte) error {
	if err := codec.Unmarshal(data, (*rewardAlias)(r)); err != nil {
		return err
	}
	var all map[string]codec.RawMessage
	if err := codec.Unmarshal(data, &all); err != nil {
		return err
	}
	for k := range all {
		if knownRewardKeys[k] {
			delete(all, k)
		}
	}
	if len(all) > 0 {
		r.Extra = all
	}
	return nil
}

func (r Reward) MarshalJSON() ([]byte, error) {
	base, err := codec.Marshal(rewardAlias(r))
	if err != nil || len(r.Extra) == 0 {
		return base, err
	}
	var out map[string]codec.RawMessage
	if err := codec.Unmarshal(base, &out); err != nil {
		return nil, err
	}
	for k, v := range r.Extra {
		if _, exists := out[k]; !exists {
			out[k] = v
		}
	}
	return codec.Marshal(out)
}

func BlankReward() Reward {
	return Reward{
		Cost: 100, IsEnabled: true, MaxPerStream: 1, MaxPerUserPerStream: 1, GlobalCooldownSeconds: 60,
		Action: "chat", OnRedeem: "fulfill", CounterScope: ScopeViewerCommand, PrefixName: true,
	}
}

type RewardsView struct {
	raw      []codec.RawMessage
	revision int
	Enabled  bool     `json:"enabled"`
	Rewards  []Reward `json:"rewards"`
}

type RewardResult struct {
	Reward  *Reward
	Failure *RewardFailure
}

func isJSONObject(raw codec.RawMessage) bool {
	for _, b := range raw {
		if strings.IndexByte(" \t\n\r", b) >= 0 {
			continue
		}
		return b == '{'
	}
	return false
}

func decodeReward(raw codec.RawMessage) (Reward, error) {
	reward := BlankReward()
	err := codec.Unmarshal(raw, &reward)
	return reward, err
}

func decodeRewards(encoded codec.RawMessage) []Reward {
	var configs struct {
		Rewards []codec.RawMessage `json:"rewards"`
	}
	_ = codec.Unmarshal(encoded, &configs)
	rewards := make([]Reward, 0, len(configs.Rewards))
	for _, raw := range configs.Rewards {
		if !isJSONObject(raw) {
			continue
		}
		reward, _ := decodeReward(raw)
		rewards = append(rewards, reward)
	}
	return rewards
}

func (s *Services) ReadRewards(ctx context.Context, userID string) (RewardsView, error) {
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return RewardsView{}, err
	}
	row := ModuleRow(rows, catalog.ModChannelpoints)
	if row == nil {
		return RewardsView{Rewards: []Reward{}}, nil
	}
	return RewardsView{Enabled: row.IsEnabled, Rewards: decodeRewards(row.Configs)}, nil
}

func (s *Services) editRewards(ctx context.Context, userID string, edit func(*RewardsView)) error {
	patch := func(rows []contract.ModuleView) (ModulePatch, error) {
		view, err := editableRewards(rows)
		if err != nil {
			return ModulePatch{}, err
		}
		edit(&view)
		var value any
		if len(view.Rewards) > 0 {
			value = view.Rewards
		}
		return ModulePatch{IsEnabled: view.Enabled, Partial: map[string]any{"rewards": value}}, nil
	}
	err := s.editModule(ctx, userID, catalog.ModChannelpoints, patch)
	if rpc.CodeOf(err) == rpc.CodeConflict {
		return s.editModule(ctx, userID, catalog.ModChannelpoints, patch)
	}
	return err
}

func (s *Services) ensureRewardCounter(ctx context.Context, userID string, reward Reward) {
	if reward.Counter == "" {
		return
	}
	if _, err := s.CreateCounter(ctx, userID, reward.Counter, reward.CounterScope); err != nil {
		s.Log.Error("[channelpoints] ensure counter failed", zap.Error(err))
	}
}

func (s *Services) PublishEventSubEnsureOptional(ctx context.Context, broadcasterID string) error {
	return s.publishEventSub(ctx, broadcasterID, map[string]string{"mode": "ensure_optional"}, false)
}

func (s *Services) CreateReward(ctx context.Context, userID string, draft Reward) (RewardResult, error) {
	remote, failure, err := s.remoteReward(ctx, rewardCreate, rewardRequest(userID, "", toWire(draft)))
	if err != nil || failure != nil {
		return RewardResult{Failure: failure}, err
	}
	created := mergeTwitch(remote, draft)
	err = s.editRewards(ctx, userID, func(view *RewardsView) {
		view.Enabled = len(view.Rewards) == 0 || view.Enabled
		view.Rewards = append(view.Rewards, created)
	})
	if err != nil {
		return RewardResult{}, err
	}
	s.ensureRewardCounter(ctx, userID, created)
	return RewardResult{Reward: &created}, s.PublishEventSubEnsureOptional(ctx, userID)
}

func replaceReward(rewards []Reward, updated Reward) []Reward {
	at := slices.IndexFunc(rewards, func(r Reward) bool { return r.ID == updated.ID })
	if at < 0 {
		return rewards
	}
	if updated.Extra == nil {
		updated.Extra = rewards[at].Extra
	}
	rewards[at] = updated
	return rewards
}

func (s *Services) missingReward(ctx context.Context, userID string, id RewardID) (*RewardFailure, error) {
	stored, err := s.RewardsForEditing(ctx, userID)
	if err != nil {
		return nil, err
	}
	if _, found := stored.FindReward(id); !found {
		return &RewardFailure{Code: domainrpc.CodeNotFound}, nil
	}
	return nil, nil
}

func (s *Services) UpdateReward(ctx context.Context, userID string, draft Reward) (RewardResult, error) {
	if draft.ID == "" {
		return RewardResult{Failure: &RewardFailure{Error: "missing reward id"}}, nil
	}
	if failure, err := s.missingReward(ctx, userID, RewardID(draft.ID)); failure != nil || err != nil {
		return RewardResult{Failure: failure}, err
	}
	remote, failure, err := s.remoteReward(ctx, rewardUpdate, rewardRequest(userID, RewardID(draft.ID), toWire(draft)))
	if err != nil || failure != nil {
		return RewardResult{Failure: failure}, err
	}
	updated := mergeTwitch(remote, draft)
	err = s.editRewards(ctx, userID, func(view *RewardsView) { view.Rewards = replaceReward(view.Rewards, updated) })
	if err != nil {
		return RewardResult{}, err
	}
	s.ensureRewardCounter(ctx, userID, updated)
	return RewardResult{Reward: &updated}, nil
}

func (v RewardsView) FindReward(id RewardID) (Reward, bool) {
	for _, reward := range v.Rewards {
		if reward.ID == string(id) {
			return reward, true
		}
	}
	return Reward{}, false
}

func (s *Services) RewardsForEditing(ctx context.Context, userID string) (RewardsView, error) {
	rows, err := s.ListModulesForEditing(ctx, userID)
	if err != nil {
		return RewardsView{}, err
	}
	return editableRewards(rows)
}

func editableRewards(rows []contract.ModuleView) (RewardsView, error) {
	row := ModuleRow(rows, catalog.ModChannelpoints)
	if row == nil {
		return RewardsView{}, nil
	}
	if len(row.Configs) == 0 {
		return RewardsView{Enabled: row.IsEnabled, revision: row.Revision}, nil
	}
	var stored struct {
		Rewards  []codec.RawMessage `json:"rewards"`
		Revision int                `json:"__rev"`
	}
	if err := codec.Unmarshal(row.Configs, &stored); err != nil {
		return RewardsView{}, err
	}
	view := RewardsView{Enabled: row.IsEnabled, raw: stored.Rewards, revision: cmp.Or(row.Revision, stored.Revision)}
	view.Rewards = make([]Reward, 0, len(stored.Rewards))
	for _, raw := range stored.Rewards {
		reward, err := decodeReward(raw)
		if err != nil {
			return RewardsView{}, err
		}
		view.Rewards = append(view.Rewards, reward)
	}
	return view, nil
}

func (s *Services) pushVisibility(ctx context.Context, userID string, id RewardID, visible bool) (*RewardFailure, error) {
	request := rewardRequest(userID, id, nil)
	request.IsEnabled = &visible
	reply, err := s.CallReward(ctx, rewardUpdate, request)
	if err != nil {
		return nil, err
	}
	return rewardRefusal(reply)
}

func (s *Services) SetRewardVisibility(ctx context.Context, userID string, current RewardsView, target Reward) (RewardResult, error) {
	if failure, err := s.pushVisibility(ctx, userID, RewardID(target.ID), target.IsEnabled); failure != nil || err != nil {
		return RewardResult{Failure: failure}, err
	}
	result, err := s.patchVisibility(ctx, userID, current, target)
	if err != nil || !result.Conflict {
		return RewardResult{Reward: &target}, err
	}
	latest, err := s.RewardsForEditing(ctx, userID)
	if err != nil {
		return RewardResult{}, err
	}
	return s.reconcileVisibility(ctx, userID, latest, visibilityChange{revision: current.revision, target: target})
}

type visibilityChange struct {
	revision int
	target   Reward
}

func (s *Services) reconcileVisibility(ctx context.Context, userID string, latest RewardsView, change visibilityChange) (RewardResult, error) {
	conflict := RewardResult{Failure: &RewardFailure{Code: domainrpc.CodeConflict}}
	if latest.revision <= change.revision {
		return conflict, nil
	}
	target := change.target
	reward, ok := latest.FindReward(RewardID(target.ID))
	if !ok {
		return conflict, nil
	}
	if reward.IsEnabled == target.IsEnabled {
		return RewardResult{Reward: &reward}, nil
	}
	reward.IsEnabled = target.IsEnabled
	confirmed, err := s.confirmVisibility(ctx, userID, reward, target)
	if err != nil || !confirmed {
		return conflict, err
	}
	result, err := s.patchVisibility(ctx, userID, latest, reward)
	if result.Conflict {
		return conflict, nil
	}
	return RewardResult{Reward: &reward}, err
}

func (s *Services) confirmVisibility(ctx context.Context, userID string, latest, target Reward) (bool, error) {
	if reflect.DeepEqual(latest, target) {
		return true, nil
	}
	if target.IsEnabled && latest.Action != target.Action {
		return false, nil
	}
	return s.remoteVisibilityMatches(ctx, userID, target)
}

func (s *Services) remoteVisibilityMatches(ctx context.Context, userID string, target Reward) (bool, error) {
	reply, err := s.CallReward(ctx, rewardList, rewardRequest(userID, "", nil))
	if err != nil {
		return false, err
	}
	if failure, err := rewardRefusal(reply); failure != nil || err != nil {
		return false, err
	}
	for _, remote := range reply.Rewards {
		if remote.ID == target.ID {
			return remote.IsEnabled == target.IsEnabled, nil
		}
	}
	return false, nil
}

func (s *Services) patchVisibility(ctx context.Context, userID string, current RewardsView, target Reward) (ModulePatchResult, error) {
	index := slices.IndexFunc(current.Rewards, func(r Reward) bool { return r.ID == target.ID })
	if index < 0 || index >= len(current.raw) {
		return ModulePatchResult{Conflict: true}, nil
	}
	var fields map[string]codec.RawMessage
	if err := codec.Unmarshal(current.raw[index], &fields); err != nil {
		return ModulePatchResult{}, err
	}
	fields["isEnabled"] = codec.RawMessage(strconv.FormatBool(target.IsEnabled))
	edited, err := codec.Marshal(fields)
	if err != nil {
		return ModulePatchResult{}, err
	}
	rewards := slices.Clone(current.raw)
	rewards[index] = edited
	return s.PatchModule(ctx, ModulePatch{
		UserID: userID, Name: catalog.ModChannelpoints, IsEnabled: current.Enabled, ExpectedRev: &current.revision,
		Partial: map[string]any{"rewards": rewards},
	})
}

func (s *Services) DeleteReward(ctx context.Context, userID string, id RewardID) (RewardResult, error) {
	if failure, err := s.missingReward(ctx, userID, id); failure != nil || err != nil {
		return RewardResult{Failure: failure}, err
	}
	reply, err := s.CallReward(ctx, rewardDelete, rewardRequest(userID, id, nil))
	if err != nil {
		return RewardResult{}, err
	}
	failure, err := rewardRefusal(reply)
	if err != nil || failure != nil {
		return RewardResult{Failure: failure}, err
	}
	return RewardResult{}, s.editRewards(ctx, userID, func(view *RewardsView) {
		view.Rewards = slices.DeleteFunc(view.Rewards, func(r Reward) bool { return r.ID == string(id) })
	})
}
