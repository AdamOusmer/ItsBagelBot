// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"regexp"
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/eventsub"
)

type fgThresholdSpec struct {
	Type   string
	Key    string
	Filter string
	Actor  string
	Tier   bool
}

const fgAdBreakKind = eventsub.ChannelAdBreakBegin
const fgChannelUpdateKind = eventsub.ChannelUpdate
const fgChatSources = "chat,sub_message"

var fgSubKinds = map[string]string{
	"any": eventsub.ChannelSubscribe, "new": eventsub.ChannelSubscribe, "gifted": eventsub.ChannelSubscribe,
	"resub": eventsub.ChannelSubMessage, "gift": eventsub.ChannelSubGift,
}

var fgThresholdFilters = map[string]fgThresholdSpec{
	eventsub.ChannelCheer:   {Type: "twitch.cheer", Key: "minBits", Filter: "amount", Actor: "cheerer"},
	eventsub.ChannelRaid:    {Type: "twitch.raid", Key: "minViewers", Filter: "viewers"},
	eventsub.ChannelSubGift: {Type: "twitch.sub_gift", Key: "minGifts", Filter: "amount", Actor: "gifter", Tier: true},
}

var fgSubMonths = map[string]string{"months": "minMonths", "streak": "minStreak"}
var fgAdMinimums = map[string]string{"seconds": "minLength"}
var fgAdStartedByWriters = map[string]string{"automatic": "true", "manual": "false"}
var fgAnonymousWriters = map[string]string{"named": "false", "anonymous": "true"}

var fgFixedEventNodes = map[string]string{
	"twitch.follow":         eventsub.ChannelFollow,
	"twitch.unban_request":  eventsub.ChannelUnbanRequest,
	"twitch.stream.online":  eventsub.StreamOnline,
	"twitch.stream.offline": eventsub.StreamOffline,
	"twitch.ad_break":       fgAdBreakKind,
	"twitch.channel_update": fgChannelUpdateKind,
}

func fgEventTrigger(kind string, filters map[string]string) domain.Trigger {
	params := map[string]any{"kind": kind}
	if filters != nil {
		params["filters"] = filters
	}
	return domain.Trigger{Type: domain.TriggerEvent, Params: fgMarshalParams(params)}
}

func fgFilteredEvent(kind string, filters map[string]string) domain.Trigger {
	if len(filters) == 0 {
		return fgEventTrigger(kind, nil)
	}
	return fgEventTrigger(kind, filters)
}

func fgTierFilter(config FlowConfig) map[string]string {
	tier := fgStr(config["tier"])
	if tier != "" && tier != "any" {
		return map[string]string{"tier": tier}
	}
	return map[string]string{}
}

func fgWriteMinimums(filters map[string]string, config FlowConfig, fields map[string]string) {
	for filterKey, configKey := range fields {
		value, ok := config[configKey]
		if !ok {
			continue
		}
		if _, isBool := value.(bool); isBool {
			continue
		}
		minimum := fgNum(value)
		if minimum == float64(int64(minimum)) && minimum >= 1 {
			filters[filterKey] = strconv.FormatInt(int64(minimum), 10)
		}
	}
}

func fgThresholdTrigger(kind string, config FlowConfig) domain.Trigger {
	threshold := fgThresholdFilters[kind]
	filters := map[string]string{}
	if threshold.Tier {
		filters = fgTierFilter(config)
	}
	if threshold.Actor != "" {
		if mapped, ok := fgAnonymousWriters[fgStr(config[threshold.Actor])]; ok {
			filters["anonymous"] = mapped
		}
	}
	fgWriteMinimums(filters, config, map[string]string{threshold.Filter: threshold.Key})
	return fgFilteredEvent(kind, filters)
}

func fgRewardTrigger(config FlowConfig) domain.Trigger {
	title := strings.TrimSpace(fgStr(config["title"]))
	chosen := fgStr(config["onRedeem"])
	if title == "" {
		params := map[string]any{"reward_id": fgStr(config["reward"])}
		if chosen != "" {
			params["on_redeem"] = chosen
		}
		return domain.Trigger{Type: domain.TriggerReward, Params: fgMarshalParams(params)}
	}
	rewardID := fgStr(config["reward"])
	if rewardID == "" {
		rewardID = setupRewardID
	}
	onRedeem := chosen
	if onRedeem == "" {
		onRedeem = fgCreatedRewardOutcome
	}
	params := map[string]any{
		"reward_id": rewardID, "title": title, "cost": fgNum(config["cost"]), "color": fgStr(config["color"]),
		"cooldown_s": fgNum(config["cooldown"]), "on_redeem": onRedeem, "input_required": fgBool(config["userInput"]),
	}
	return domain.Trigger{Type: domain.TriggerReward, Params: fgMarshalParams(params)}
}

func fgBangName(name string) string {
	if name == "" || strings.HasPrefix(name, "!") {
		return name
	}
	return "!" + name
}

func fgAliasList(text string) []string {
	var out []string
	for _, a := range strings.Split(text, ",") {
		a = strings.TrimSpace(a)
		if a != "" {
			out = append(out, a)
		}
	}
	return out
}

func fgStoredAliases(config FlowConfig) ([]string, bool) {
	imported, ok := config["importedAliases"].(string)
	if !ok {
		return nil, false
	}
	aliases := strings.Split(imported, "\n")
	if fgStr(config["aliases"]) == strings.Join(aliases, ", ") {
		return aliases, true
	}
	return nil, false
}

func fgChatTrigger(config FlowConfig, params map[string]any, aliases []string) domain.Trigger {
	if fgBool(config["caseSensitive"]) {
		params["case_sensitive"] = true
	}
	if fgBool(config["subMessages"]) {
		sources := fgStr(config["importedSources"])
		if sources == "" {
			sources = fgChatSources
		}
		params["sources"] = strings.Split(sources, ",")
	}
	if len(aliases) > 0 {
		params["aliases"] = aliases
	}
	return domain.Trigger{Type: domain.TriggerCommand, Params: fgMarshalParams(params)}
}

func fgCommandTrigger(config FlowConfig) domain.Trigger {
	name := fgStr(config["trigger"])
	nm := name
	if fgStr(config["importedName"]) != name {
		nm = fgBangName(strings.TrimSpace(name))
	}
	params := map[string]any{"name": nm}
	if fgStr(config["match"]) == "exact" {
		params["match"] = "exact"
	}
	var aliases []string
	if stored, ok := fgStoredAliases(config); ok {
		aliases = stored
	} else {
		for _, a := range fgAliasList(fgStr(config["aliases"])) {
			aliases = append(aliases, fgBangName(a))
		}
	}
	return fgChatTrigger(config, params, aliases)
}

const fgWordStart = `(?:^|[^\p{L}\p{N}_])`
const fgWordEnd = `(?:$|[^\p{L}\p{N}_])`

var fgEscapeWordPattern = regexp.MustCompile(`[\\.*+?^$()\[\]{}|]`)

func fgEscapeWord(word string) string {
	return fgEscapeWordPattern.ReplaceAllStringFunc(word, func(ch string) string {
		if ch == `\` {
			return `\x5c`
		}
		return `\` + ch
	})
}

var fgUnescapeWordPattern = regexp.MustCompile(`\\x5c|\\(.)`)

func fgUnescapeWord(body string) string {
	return fgUnescapeWordPattern.ReplaceAllStringFunc(body, func(m string) string {
		if m == `\x5c` {
			return `\`
		}
		return m[1:]
	})
}

func fgWordPattern(word string) string {
	if word == "" {
		return ""
	}
	return fgWordStart + fgEscapeWord(word) + fgWordEnd
}

func fgWordTrigger(config FlowConfig) domain.Trigger {
	word := fgStr(config["word"])
	if fgStr(config["match"]) == "anywhere" {
		var aliases []string
		if stored, ok := fgStoredAliases(config); ok {
			aliases = stored
		} else {
			aliases = fgAliasList(fgStr(config["aliases"]))
		}
		return fgChatTrigger(config, map[string]any{"name": word, "match": "anywhere"}, aliases)
	}
	literal := word
	if fgStr(config["importedWord"]) != word {
		literal = strings.TrimSpace(word)
	}
	name := word
	if fgStr(config["match"]) != "pattern" {
		name = fgWordPattern(literal)
	}
	return fgChatTrigger(config, map[string]any{"name": name, "match": "regex"}, nil)
}

func fgSubVariantFromFilter(isGift string, present bool) (string, bool) {
	if !present {
		return "any", true
	}
	switch isGift {
	case "false":
		return "new", true
	case "true":
		return "gifted", true
	default:
		return "", false
	}
}

func fgSubTrigger(config FlowConfig) (domain.Trigger, bool) {
	variant := fgStr(config["variant"])
	if variant == "" {
		variant = "any"
	}
	kind, known := fgSubKinds[variant]
	if !known {
		return domain.Trigger{}, false
	}
	if variant == "gift" {
		return fgThresholdTrigger(kind, config), true
	}
	filters := fgTierFilter(config)
	if variant == "new" || variant == "gifted" {
		filters["is_gift"] = strconv.FormatBool(variant == "gifted")
	}
	if variant == "resub" {
		fgWriteMinimums(filters, config, fgSubMonths)
	}
	return fgFilteredEvent(kind, filters), true
}

func fgTimerTrigger(config FlowConfig) domain.Trigger {
	params := map[string]any{"interval_s": fgNum(config["every"]), "min_chat_lines": fgNum(config["chatLines"])}
	if jitter := fgNum(config["jitter"]); jitter != 0 {
		params["random_jitter_s"] = jitter
	}
	if fgBool(config["offline"]) {
		params["offline_ok"] = true
	}
	return domain.Trigger{Type: domain.TriggerTimer, Params: fgMarshalParams(params)}
}

func fgAdStartedByOption(value string, present bool) (string, bool) {
	if !present {
		return "any", true
	}
	switch strings.ToLower(value) {
	case "true":
		return "automatic", true
	case "false":
		return "manual", true
	default:
		return "", false
	}
}

func fgAdBreakTrigger(config FlowConfig) domain.Trigger {
	filters := map[string]string{}
	if mapped, ok := fgAdStartedByWriters[fgStr(config["startedBy"])]; ok {
		filters["automatic"] = mapped
	}
	fgWriteMinimums(filters, config, fgAdMinimums)
	return fgFilteredEvent(fgAdBreakKind, filters)
}

func fgChannelUpdateTrigger(config FlowConfig) domain.Trigger {
	category := fgStr(config["category"])
	filters := map[string]string{}
	if category != "" {
		filters["category"] = category
	}
	return fgFilteredEvent(fgChannelUpdateKind, filters)
}

var fgTriggerWriters = map[string]func(FlowConfig) (domain.Trigger, bool){
	"countdown.finished": func(config FlowConfig) (domain.Trigger, bool) {
		return domain.Trigger{Type: domain.TriggerCountdown, Params: fgMarshalParams(map[string]any{"name": fgRecipeName(config["name"])})}, true
	},
	"twitch.chat.command": func(config FlowConfig) (domain.Trigger, bool) { return fgCommandTrigger(config), true },
	"twitch.chat.word":    func(config FlowConfig) (domain.Trigger, bool) { return fgWordTrigger(config), true },
	"twitch.follow":       func(FlowConfig) (domain.Trigger, bool) { return fgEventTrigger(eventsub.ChannelFollow, nil), true },
	"twitch.unban_request": func(FlowConfig) (domain.Trigger, bool) {
		return fgEventTrigger(eventsub.ChannelUnbanRequest, nil), true
	},
	"twitch.stream.online":  func(FlowConfig) (domain.Trigger, bool) { return fgEventTrigger(eventsub.StreamOnline, nil), true },
	"twitch.stream.offline": func(FlowConfig) (domain.Trigger, bool) { return fgEventTrigger(eventsub.StreamOffline, nil), true },
	"twitch.sub":            fgSubTrigger,
	"twitch.sub_gift": func(config FlowConfig) (domain.Trigger, bool) {
		return fgThresholdTrigger(fgSubKinds["gift"], config), true
	},
	"twitch.cheer": func(config FlowConfig) (domain.Trigger, bool) {
		return fgThresholdTrigger(eventsub.ChannelCheer, config), true
	},
	"twitch.raid": func(config FlowConfig) (domain.Trigger, bool) {
		return fgThresholdTrigger(eventsub.ChannelRaid, config), true
	},
	"twitch.reward":         func(config FlowConfig) (domain.Trigger, bool) { return fgRewardTrigger(config), true },
	"twitch.ad_break":       func(config FlowConfig) (domain.Trigger, bool) { return fgAdBreakTrigger(config), true },
	"twitch.channel_update": func(config FlowConfig) (domain.Trigger, bool) { return fgChannelUpdateTrigger(config), true },
	"schedule.timer":        func(config FlowConfig) (domain.Trigger, bool) { return fgTimerTrigger(config), true },
	"schedule.manual":       func(FlowConfig) (domain.Trigger, bool) { return domain.Trigger{Type: domain.TriggerManual}, true },
}

func fgWriteTrigger(nodeType string, config FlowConfig) (domain.Trigger, bool) {
	writer, ok := fgTriggerWriters[nodeType]
	if !ok {
		return domain.Trigger{}, false
	}
	return writer(config)
}

func fgTriggerAmountUnit(nodeType string, config FlowConfig) (string, bool) {
	trigger, ok := fgWriteTrigger(nodeType, config)
	if !ok {
		return "", false
	}
	return fgAmountUnit(trigger)
}
