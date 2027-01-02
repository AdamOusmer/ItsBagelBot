// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"

	"go.uber.org/zap"

	domain "ItsBagelBot/internal/domain/automation"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"
	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/codec"
)

func (f *FlowStore) settled(source string, load func() (flow.ChoiceList, error)) flow.ChoiceList {
	list, err := load()
	if err != nil {
		f.s.Log.Warn("[flows] choice list unavailable", zap.Error(err), zap.String("source", source))
		return flow.Unavailable("")
	}
	return list
}

type flowRewardRef struct{ ID, Title string }

func flowRewardOptions(rewards []flowRewardRef) []flow.ChoiceOption {
	options := []flow.ChoiceOption{}
	for _, reward := range rewards {
		if reward.ID == "" {
			continue
		}
		label := reward.Title
		if label == "" {
			label = reward.ID
		}
		options = append(options, flow.ChoiceOption{Value: reward.ID, Label: label})
	}
	return options
}

func (f *FlowStore) RewardChoices(ctx context.Context, userID twitchID) flow.ChoiceList {
	return f.settled("rewards", func() (flow.ChoiceList, error) {
		view, err := f.s.ReadLiveRewards(ctx, userID)
		refs := make([]flowRewardRef, 0, len(view.Rewards))
		for _, reward := range view.Rewards {
			refs = append(refs, flowRewardRef{reward.ID, reward.Title})
		}
		return flow.ChoiceList{Options: flowRewardOptions(refs)}, err
	})
}

func (f *FlowStore) ManageableRewardChoices(ctx context.Context, userID twitchID) flow.ChoiceList {
	return f.settled("manageableRewards", func() (flow.ChoiceList, error) {
		rewards, unavailable, err := f.p.FlowRewardsManageable(ctx, userID)
		if err != nil || unavailable {
			return flow.Unavailable(""), err
		}
		refs := make([]flowRewardRef, 0, len(rewards))
		for _, reward := range rewards {
			refs = append(refs, flowRewardRef{reward.ID, reward.Title})
		}
		return flow.ChoiceList{Options: flowRewardOptions(refs)}, nil
	})
}

func (f *FlowStore) CounterChoices(ctx context.Context, userID string) flow.ChoiceList {
	return f.settled("counters", func() (flow.ChoiceList, error) {
		counters, err := f.s.ListCounters(ctx, userID)
		options := []flow.ChoiceOption{}
		for _, counter := range counters {
			options = append(options, flow.ChoiceOption{Value: counter.Name, Label: counter.Name})
		}
		return flow.ChoiceList{Options: options}, err
	})
}

func (f *FlowStore) RecipeChoices(ctx context.Context, userID, current string) flow.ChoiceList {
	return f.settled("recipes", func() (flow.ChoiceList, error) {
		rows, err := f.s.AutomationList(ctx, userID)
		recipes := make([]flow.RecipeChoice, 0, len(rows))
		for _, row := range rows {
			recipes = append(recipes, flow.RecipeChoice{ID: row.ID, Name: row.Name})
		}
		return flow.ChoiceList{Options: flow.RecipeOptions(recipes, current)}, err
	})
}

func (f *FlowStore) namedTimerChoices(ctx context.Context, userID, source string, namesOf func(domain.Definition) []string) flow.ChoiceList {
	return f.settled(source, func() (flow.ChoiceList, error) {
		rows, err := f.s.AutomationList(ctx, userID)
		seen := map[string]bool{}
		options := []flow.ChoiceOption{}
		for _, row := range rows {
			for _, name := range namesOf(row.Definition) {
				if !seen[name] {
					seen[name] = true
					options = append(options, flow.ChoiceOption{Value: name, Label: fmt.Sprintf("%s, in %s", name, row.Name)})
				}
			}
		}
		return flow.ChoiceList{Options: options}, err
	})
}

func (f *FlowStore) NamedCooldownChoices(ctx context.Context, userID string) flow.ChoiceList {
	return f.namedTimerChoices(ctx, userID, "namedCooldowns", domain.OwnedCooldownNames)
}

func (f *FlowStore) NamedCountdownChoices(ctx context.Context, userID string) flow.ChoiceList {
	return f.namedTimerChoices(ctx, userID, "namedCountdowns", domain.OwnedCountdownNames)
}

func (f *FlowStore) SceneChoices(ctx context.Context, userID string, target GoveeTarget) flow.ChoiceList {
	return f.settled("scenes", func() (flow.ChoiceList, error) {
		result := f.s.GoveeStore(userID).ListScenes(ctx, target)
		if result.Code == "key_rejected" {
			return flow.Unavailable("keyRejected"), nil
		}
		if result.Code != "" {
			return flow.Unavailable(""), nil
		}
		options := []flow.ChoiceOption{}
		for _, scene := range result.Scenes {
			label := scene.Name
			if label == "" {
				label = scene.ID
			}
			options = append(options, flow.ChoiceOption{Value: scene.ID, Label: label, Meta: map[string]string{"sceneType": scene.Type, "sceneInstance": scene.Instance, "sceneValue": compactJSON(scene.Value)}})
		}
		return flow.ChoiceList{Options: options}, nil
	})
}

func compactJSON(raw []byte) string {
	var out bytes.Buffer
	if err := codec.Compact(&out, raw); err != nil {
		return string(raw)
	}
	return out.String()
}

func (f *FlowStore) namedSource(ctx context.Context, userID, source string) flow.ChoiceList {
	switch source {
	case "rewards":
		return f.RewardChoices(ctx, userID)
	case "manageableRewards":
		return f.ManageableRewardChoices(ctx, userID)
	}
	return f.RecipeChoices(ctx, userID, "")
}

func (f *FlowStore) AttachChoiceNames(ctx context.Context, userID string, nodes []flow.FlowNode) {
	bySource := map[string][]flow.NamedLookup{}
	for _, lookup := range flow.UnnamedChoiceLookups(nodes) {
		bySource[lookup.Source] = append(bySource[lookup.Source], lookup)
	}
	var wg sync.WaitGroup
	for source, lookups := range bySource {
		wg.Add(1)
		go func() {
			defer wg.Done()
			options := f.namedSource(ctx, userID, source).Options
			for _, lookup := range lookups {
				if label := choiceLabel(options, lookup.Value); label != "" {
					lookup.Node.Config[lookup.NameKey] = label
				}
			}
		}()
	}
	wg.Wait()
}

func choiceLabel(options []flow.ChoiceOption, value string) string {
	for _, option := range options {
		if option.Value == value && option.Label != "" {
			return option.Label
		}
	}
	return ""
}

func (s *Services) FlowCurrentLogin(ctx context.Context, userID string) string {
	reply, err := s.AccountAge(ctx, outgressrpc.AccountAgeRequest{TargetID: userID})
	ownAccount := accountFound(reply) && reply.TargetID == userID
	if err != nil || !ownAccount {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(reply.Login))
}

func (s *Services) AttachLogins(ctx context.Context, nodes []flow.FlowNode) {
	var wg sync.WaitGroup
	for i := range nodes {
		userID, _ := nodes[i].Config["userId"].(string)
		if nodes[i].Type != "cond.user" || userID == "" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if login := s.FlowCurrentLogin(ctx, userID); login != "" {
				nodes[i].Config["login"] = login
			}
		}()
	}
	wg.Wait()
}
