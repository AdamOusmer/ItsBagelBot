// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"ItsBagelBot/app/twitch/sesame/engine/scope"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

const checkinCounter = "checkin"

func (p *Pipeline) syncCheckin(ctx context.Context, c *module.Context, views map[string]projection.ModuleView) bool {
	if !p.checkinSource(c) {
		return false
	}
	set, ok := checkinMessage(&c.Env)
	if !ok {
		return false
	}
	reward := checkinReward(views[catalog.ModChannelpoints])
	if reward == "" || p.loyalty == nil {
		return false
	}
	set.BroadcasterID, set.Command = c.BroadcasterID, reward
	ref := EffectRef{Identity: EventIdentity(&c.Env), Effect: CounterEffect(set.Name)}
	c.Failure = p.dedup.Effect(ctx, ref, func(ctx context.Context) error {
		return p.saveCheckin(ctx, set)
	})
	return true
}

func (p *Pipeline) checkinSource(c *module.Context) bool {
	if p.checkinChannelID == "" || c.Env.BroadcasterUserID != p.checkinChannelID {
		return false
	}
	if c.Env.ChatterUserID != p.checkinChannelID || c.BroadcasterID == 0 {
		return false
	}
	return c.Env.Origin != "trial"
}

type checkinSettings struct {
	Enabled bool `json:"checkinSync"`
	Rewards []struct {
		Title   string `json:"title"`
		Counter string `json:"counter"`
	} `json:"rewards"`
}

func checkinReward(view projection.ModuleView) string {
	var cfg checkinSettings
	if !view.IsEnabled || codec.Unmarshal(view.Configs, &cfg) != nil {
		return ""
	}
	if !cfg.Enabled {
		return ""
	}
	return cfg.rewardTitle()
}

func (cfg checkinSettings) rewardTitle() string {
	var title string
	for _, reward := range cfg.Rewards {
		if NormalizeCounterName(reward.Counter) != checkinCounter {
			continue
		}
		next := NormalizeCounterName(reward.Title)
		if title != "" || next == "" {
			return ""
		}
		title = next
	}
	return title
}

func checkinMessage(env *lane.Envelope) (CounterAssignment, bool) {
	words := strings.Fields(env.Text)
	user := checkinField(words, "cs_u")
	login := validate.NormalizeLogin(user)
	if user == "cs_b" || validate.Login(login) != nil {
		return CounterAssignment{}, false
	}
	value, err := strconv.ParseUint(checkinField(words, "cs_b"), 10, 63)
	if err != nil {
		return CounterAssignment{}, false
	}
	id := scope.MentionedViewerID(env.Mentions, login)
	if id == 0 && strings.HasPrefix(user, "@") {
		return CounterAssignment{}, false
	}
	return CounterAssignment{
		Name: checkinCounter, ViewerID: id, ViewerLogin: login, Value: int64(value), RequireTarget: true,
	}, true
}

func checkinField(words []string, marker string) string {
	i := slices.Index(words, marker)
	if i < 0 || i+1 == len(words) {
		return ""
	}
	if slices.Contains(words[i+1:], marker) {
		return ""
	}
	return strings.TrimRight(words[i+1], ",.!?;:")
}

func (p *Pipeline) saveCheckin(ctx context.Context, set CounterAssignment) error {
	id, err := p.checkinViewer(ctx, set)
	if err != nil || id == 0 {
		p.log.Warn("check-in viewer unavailable", module.BIDField(set.BroadcasterID), zap.Error(err))
		return err
	}
	set.ViewerID = id
	ready, err := p.checkinDestination(ctx, set)
	if !ready || err != nil {
		p.log.Warn("check-in reward counter unavailable", module.BIDField(set.BroadcasterID), zap.Error(err))
		return err
	}
	found, err := p.loyalty.CounterSet(ctx, set)
	if err != nil || !found {
		p.log.Warn("check-in counter write failed", module.BIDField(set.BroadcasterID), zap.Error(err))
	}
	return err
}

func (p *Pipeline) checkinDestination(ctx context.Context, set CounterAssignment) (bool, error) {
	counter, found, err := p.loyalty.CounterPeek(ctx, CounterTarget{
		BroadcasterID: set.BroadcasterID, Name: set.Name, Command: set.Command, ViewerID: set.ViewerID,
	})
	return found && counter.Scope == data.CounterScopeViewerCommand, err
}

func (p *Pipeline) checkinViewer(ctx context.Context, set CounterAssignment) (uint64, error) {
	if set.ViewerID != 0 || p.accounts == nil {
		return set.ViewerID, nil
	}
	raw, found, err := p.accounts.ResolveLogin(ctx, set.ViewerLogin)
	if err != nil || !found {
		return 0, err
	}
	return strconv.ParseUint(raw, 10, 64)
}
