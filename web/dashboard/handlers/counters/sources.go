// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/tmpl"
	"ItsBagelBot/web/dashboard/services"
)

type counterSource struct {
	ID    string `json:"value"`
	Label string `json:"label"`
}

type sources []counterSource

func referencesCounter(command projection.CommandView, counter services.CounterDef) bool {
	if tmpl.NormalizeName(command.BumpCounter) == counter.Name {
		return true
	}
	if !tmpl.HasBrace(command.Response) {
		return false
	}
	return referencesToken(command.Response, counter.Name)
}

func referencesToken(response, name string) bool {
	for _, token := range tmpl.WithCondRefs(tmpl.Lex(response)) {
		if token.Name != "counter" && token.Name != "count" {
			continue
		}
		if strings.TrimPrefix(tmpl.NormalizeName(token.Payload), "target:") == name {
			return true
		}
	}
	return false
}

func linkedRewards(rewards []services.Reward, counter services.CounterDef) sources {
	options := sources{}
	for _, r := range rewards {
		if r.ID != "" && r.Counter == counter.Name {
			options = append(options, counterSource{ID: r.ID, Label: r.Title})
		}
	}
	return options
}

func counterSources(ctx context.Context, uid string, counter services.CounterDef, selectedID string) (sources, error) {
	svc := services.From(ctx)
	var view services.RewardsView
	var commands []projection.CommandView
	var rewardErr, commandErr error
	var wg sync.WaitGroup
	wg.Go(func() { view, rewardErr = svc.ReadLiveRewards(ctx, uid) })
	if selectedID == "" || strings.HasPrefix(selectedID, "!") {
		wg.Go(func() { commands, commandErr = svc.ListCommands(ctx, uid) })
	}
	wg.Wait()
	if err := errors.Join(rewardErr, commandErr); err != nil {
		return nil, err
	}
	rewards := linkedRewards(view.Rewards, counter)
	if len(commands) == 0 {
		return rewards, nil
	}
	return combineSources(rewards, commands, counter), nil
}

func combineSources(rewards sources, commands []projection.CommandView, counter services.CounterDef) sources {
	buckets := rewards.bucketNames()
	options := rewards
	for _, command := range commands {
		if !referencesCounter(command, counter) {
			continue
		}
		if _, exists := buckets[command.Name]; exists {
			continue
		}
		label := "!" + command.Name
		options = append(options, counterSource{ID: label, Label: label})
	}
	return options
}

func (options sources) bucketNames() map[string]struct{} {
	buckets := make(map[string]struct{}, len(options))
	for _, option := range options {
		buckets[tmpl.NormalizeName(option.Label)] = struct{}{}
	}
	return buckets
}

func (options sources) selected(id string) (counterSource, bool) {
	if id == "" && len(options) == 1 {
		return options[0], true
	}
	i := slices.IndexFunc(options, func(option counterSource) bool { return option.ID == id })
	if i < 0 {
		return counterSource{}, false
	}
	return options[i], true
}

func (options sources) command(input counterSource) (string, error) {
	if len(options) == 0 && input.ID == "" {
		return services.NormalizeCounterName(input.Label), nil
	}
	source, ok := options.selected(input.ID)
	if !ok && input.ID == "" {
		return "", nil
	}
	changed := input.Label != "" && input.Label != source.Label
	if !ok || changed {
		return "", errUnknownCounter
	}
	return tmpl.NormalizeName(source.Label), nil
}

func counterCommand(c call, counter *services.CounterDef) (string, error) {
	if scope := c.Form.Text("scope"); scope != "" && scope != string(counter.Scope) {
		return "", errUnknownCounter
	}
	if counter.Scope == services.ScopeViewer {
		return "", nil
	}
	input := counterSource{ID: c.Form.Text("source_id"), Label: c.Form.Text("command")}
	options, err := counterSources(c.Request.Context(), c.UserID, *counter, input.ID)
	if err != nil {
		return "", err
	}
	return options.command(input)
}
