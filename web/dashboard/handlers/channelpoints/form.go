// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package channelpoints

import (
	"errors"
	"math"

	"ItsBagelBot/internal/domain/voiceplan"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/services"
)

const (
	unlimited      = -1
	promptMax      = 200
	messageMax     = 400
	perStreamMax   = 1_000_000
	cooldownMax    = 604_800
	pointsMax      = 100_000_000
	defaultCost    = 100
	defaultSeconds = 60
)

var errNullReward = errors.New("reward is null")

func text(value any, limit int, trim bool) string {
	content := services.JSString(value)
	if trim {
		content = importer.TrimJS(content)
	}
	if limit == unlimited {
		return content
	}
	return kit.UTF16Prefix(content, limit)
}

func flag(value any, fallback bool) bool {
	if fallback {
		return value != false
	}
	return value == true
}

func oneOf[T ~string](value any, allowed []T, fallback T) T {
	chosen, _ := value.(string)
	for _, option := range allowed {
		if string(option) == chosen {
			return option
		}
	}
	return fallback
}

func hexOrEmpty(value any) string {
	content := text(value, unlimited, false)
	if services.IsHexColor(content) {
		return content
	}
	return ""
}

func counterScope(value any) services.CounterScope {
	chosen, _ := value.(string)
	if services.ValidCounterScope(chosen) {
		return services.CounterScope(chosen)
	}
	return services.ScopeViewerCommand
}

func voiceOrEmpty(value any) string {
	chosen, _ := value.(string)
	if chosen == "" || voiceplan.ValidVoice(chosen) {
		return chosen
	}
	return ""
}

func styleOrEmpty(value any) string {
	chosen, _ := value.(string)
	if chosen == "" || voiceplan.Style(chosen) != "" {
		return chosen
	}
	return ""
}

func normaliseReward(body map[string]any) services.Reward {
	reward := services.Reward{
		ID:                         text(body["id"], unlimited, false),
		Title:                      text(body["title"], unlimited, true),
		Cost:                       services.ClampInt(body["cost"], services.RewardCostMin, services.RewardCostMax, defaultCost),
		Prompt:                     text(body["prompt"], promptMax, false),
		BackgroundColor:            hexOrEmpty(body["backgroundColor"]),
		IsEnabled:                  flag(body["isEnabled"], true),
		IsPaused:                   flag(body["isPaused"], false),
		IsUserInputRequired:        flag(body["isUserInputRequired"], false),
		MaxPerStreamEnabled:        flag(body["maxPerStreamEnabled"], false),
		MaxPerStream:               services.ClampInt(body["maxPerStream"], 1, perStreamMax, 1),
		MaxPerUserPerStreamEnabled: flag(body["maxPerUserPerStreamEnabled"], false),
		MaxPerUserPerStream:        services.ClampInt(body["maxPerUserPerStream"], 1, perStreamMax, 1),
		GlobalCooldownEnabled:      flag(body["globalCooldownEnabled"], false),
		GlobalCooldownSeconds:      services.ClampInt(body["globalCooldownSeconds"], 1, cooldownMax, defaultSeconds),
		Action:                     oneOf(body["action"], services.RewardActions, "none"),
		Message:                    text(body["message"], messageMax, false),
		OnRedeem:                   oneOf(body["onRedeem"], services.RewardOnRedeemModes, "leave"),
		Counter:                    services.NormalizeCounterName(text(body["counter"], unlimited, true)),
		CounterScope:               counterScope(body["counterScope"]),
		Points:                     services.ClampInt(body["points"], 0, pointsMax, 0),
		LiveOnly:                   flag(body["liveOnly"], false),
		Voice:                      voiceOrEmpty(body["voice"]),
		Style:                      styleOrEmpty(body["style"]),
		PrefixName:                 flag(body["prefixName"], true),
	}
	if reward.Action == "speak" {
		reward.IsUserInputRequired = true
	}
	return reward
}

func parseReward(raw string) (services.Reward, bool, error) {
	var parsed any
	if codec.Unmarshal([]byte(raw), &parsed) != nil {
		return services.Reward{}, false, nil
	}
	if parsed == nil {
		return services.Reward{}, false, errNullReward
	}
	body, _ := parsed.(map[string]any)
	reward := normaliseReward(body)
	return reward, services.IsValidRewardTitle(reward.Title), nil
}

func parseRewardForm(form forms.Form) (services.Reward, bool, error) {
	draft, ok, err := parseReward(form.Text("reward"))
	if err != nil || !ok {
		return draft, false, err
	}
	counterRequired := form.Text("counter_enabled") == "true"
	return draft, !counterRequired || draft.Counter != "", nil
}

type coreCheck struct {
	message string
	valid   bool
}

func ParseRewardCore(get func(name string) string) (services.RewardCore, string) {
	title, color, reply := importer.TrimJS(get("title")), importer.TrimJS(get("color")), importer.TrimJS(get("replyMessage"))
	cost := math.Trunc(services.JSNumber(get("cost")))
	checks := []coreCheck{
		{"Title is required (max 45 characters).", services.IsValidRewardTitle(title)},
		{"Enter a valid point cost.", services.IsValidRewardCost(cost)},
		{"Pick a valid colour.", color == "" || services.IsHexColor(color)},
		{"Reply is too long (max 200 characters).", importer.UTF16Len(reply) <= services.RewardReplyMax},
	}
	core := services.RewardCore{
		Title: title, Cost: int(cost), Color: color, ReplyMessage: reply,
		OnRedeem: string(oneOf(get("onRedeem"), services.RewardOnRedeemModes, "fulfill")),
		Cooldown: services.ClampInt(get("cooldown"), 0, services.RewardCooldownMax, 0),
	}
	for _, check := range checks {
		if !check.valid {
			return services.RewardCore{}, check.message
		}
	}
	return core, ""
}
