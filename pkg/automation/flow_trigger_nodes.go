// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"cmp"
	"maps"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
)

type fgTriggerSeed struct {
	Type   string
	Config FlowConfig
}

func fgLiteralWord(pattern string) (string, bool) {
	if !strings.HasPrefix(pattern, fgWordStart) || !strings.HasSuffix(pattern, fgWordEnd) {
		return "", false
	}
	word := fgUnescapeWord(pattern[len(fgWordStart) : len(pattern)-len(fgWordEnd)])
	if fgWordPattern(word) == pattern {
		return word, true
	}
	return "", false
}

func fgReadChatSettings(params map[string]any) FlowConfig {
	sourcesAny, _ := params["sources"].([]any)
	var sources []string
	for _, s := range sourcesAny {
		sources = append(sources, fgStr(s))
	}
	subMessages := false
	for _, s := range sources {
		if s == "sub_message" {
			subMessages = true
		}
	}
	config := FlowConfig{"caseSensitive": params["case_sensitive"] == true, "subMessages": subMessages}
	imported := strings.Join(sources, ",")
	if subMessages && imported != fgChatSources {
		config["importedSources"] = imported
	}
	return config
}

func fgReadChatAliases(params map[string]any, config FlowConfig) {
	aliasesAny, _ := params["aliases"].([]any)
	if len(aliasesAny) == 0 {
		return
	}
	aliases := make([]string, len(aliasesAny))
	for i, a := range aliasesAny {
		aliases[i] = fgStr(a)
	}
	config["aliases"] = strings.Join(aliases, ", ")
	parsed := fgAliasList(fgStr(config["aliases"]))
	var authored []string
	if fgStr(params["match"]) == "anywhere" {
		authored = parsed
	} else {
		for _, p := range parsed {
			authored = append(authored, fgBangName(p))
		}
	}
	if strings.Join(authored, "\n") != strings.Join(aliases, "\n") {
		config["importedAliases"] = strings.Join(aliases, "\n")
	}
}

func fgWordNode(params map[string]any, config FlowConfig) fgTriggerSeed {
	name := fgStr(params["name"])
	match := fgStr(params["match"])
	word, hasWord := "", false
	if match == "regex" {
		word, hasWord = fgLiteralWord(name)
	}
	if hasWord {
		fgSetLiteralWord(config, word)
	} else {
		config["word"] = name
		config["match"] = fgPatternMode(match)
	}
	return fgTriggerSeed{Type: "twitch.chat.word", Config: config}
}

func fgPatternMode(match string) string {
	if match == "anywhere" {
		return "anywhere"
	}
	return "pattern"
}

func fgSetLiteralWord(config FlowConfig, word string) {
	config["word"] = word
	config["match"] = "word"
	if word != strings.TrimSpace(word) {
		config["importedWord"] = word
	}
}

var fgCommandKeys = map[string]bool{"name": true, "aliases": true, "match": true, "case_sensitive": true, "sources": true}

func fgCommandNode(params map[string]any) (fgTriggerSeed, bool) {
	for key := range params {
		if !fgCommandKeys[key] {
			return fgTriggerSeed{}, false
		}
	}
	config := fgReadChatSettings(params)
	fgReadChatAliases(params, config)
	match := fgStr(params["match"])
	if match == "regex" || match == "anywhere" {
		return fgWordNode(params, config), true
	}
	match = cmp.Or(match, "start")
	if match != "start" && match != "exact" {
		return fgTriggerSeed{}, false
	}
	name := fgStr(params["name"])
	config["trigger"] = name
	if name != fgBangName(strings.TrimSpace(name)) {
		config["importedName"] = name
	}
	config["match"] = match
	return fgTriggerSeed{Type: "twitch.chat.command", Config: config}, true
}

func fgRewardNode(params map[string]any) (fgTriggerSeed, bool) {
	id := fgStr(params["reward_id"])
	title := fgStr(params["title"])
	onRedeem := fgStr(params["on_redeem"])
	if onRedeem == "" {
		onRedeem = fgDefaultRewardOutcome
	}
	if title == "" {
		config := FlowConfig{"reward": id}
		if fgStr(params["on_redeem"]) != "" {
			config["onRedeem"] = onRedeem
		}
		return fgTriggerSeed{Type: "twitch.reward", Config: config}, true
	}
	reward := id
	if reward == setupRewardID {
		reward = ""
	}
	config := FlowConfig{
		"reward": reward, "title": title, "cost": fgNum(params["cost"]), "color": fgStr(params["color"]),
		"cooldown": fgNum(params["cooldown_s"]), "onRedeem": onRedeem, "userInput": params["input_required"] == true,
	}
	return fgTriggerSeed{Type: "twitch.reward", Config: config}, true
}

func fgTimerNode(params map[string]any) (fgTriggerSeed, bool) {
	config := FlowConfig{
		"every": fgNum(params["interval_s"]), "jitter": fgNum(params["random_jitter_s"]),
		"chatLines": fgNum(params["min_chat_lines"]), "offline": params["offline_ok"] == true,
	}
	return fgTriggerSeed{Type: "schedule.timer", Config: config}, true
}

func fgFiltersOf(v any) map[string]string {
	m, _ := v.(map[string]any)
	out := map[string]string{}
	for k, val := range m {
		out[k] = fgStr(val)
	}
	return out
}

func fgOnlyFilters(filters map[string]string, allowed []string) bool {
	set := map[string]bool{}
	for _, a := range allowed {
		set[a] = true
	}
	for k := range filters {
		if !set[k] {
			return false
		}
	}
	return true
}

func fgReadMinimums(filters map[string]string, fields map[string]string) FlowConfig {
	out := FlowConfig{}
	for filterKey, configKey := range fields {
		if v, ok := filters[filterKey]; ok {
			out[configKey] = fgNum(v)
		}
	}
	return out
}

func fgAdBreakConfig(filters map[string]string) (FlowConfig, bool) {
	if !fgOnlyFilters(filters, []string{"automatic", "seconds"}) {
		return nil, false
	}
	value, present := filters["automatic"]
	startedBy, ok := fgAdStartedByOption(strings.ToLower(value), present)
	if !ok {
		return nil, false
	}
	config := fgReadMinimums(filters, fgAdMinimums)
	config["startedBy"] = startedBy
	return config, true
}

func fgChannelUpdateConfig(filters map[string]string) (FlowConfig, bool) {
	if !fgOnlyFilters(filters, []string{"category"}) {
		return nil, false
	}
	if v, ok := filters["category"]; ok {
		return FlowConfig{"category": v}, true
	}
	return FlowConfig{}, true
}

var fgFixedEventConfigs = map[string]func(map[string]string) (FlowConfig, bool){
	"twitch.ad_break": fgAdBreakConfig, "twitch.channel_update": fgChannelUpdateConfig,
}

func fgFixedEventNode(nodeType string, filters map[string]string) (fgTriggerSeed, bool) {
	if read, ok := fgFixedEventConfigs[nodeType]; ok {
		config, ok2 := read(filters)
		if !ok2 {
			return fgTriggerSeed{}, false
		}
		return fgTriggerSeed{Type: nodeType, Config: config}, true
	}
	if !fgOnlyFilters(filters, nil) {
		return fgTriggerSeed{}, false
	}
	return fgTriggerSeed{Type: nodeType, Config: FlowConfig{}}, true
}

func fgThresholdNode(threshold fgThresholdSpec, filters map[string]string) (fgTriggerSeed, bool) {
	allowed := []string{threshold.Filter}
	if threshold.Actor != "" {
		allowed = append(allowed, "anonymous")
	}
	if threshold.Tier {
		allowed = append(allowed, "tier")
	}
	if !fgOnlyFilters(filters, allowed) {
		return fgTriggerSeed{}, false
	}
	anonymousVal, hasAnon := filters["anonymous"]
	actor, ok := fgAnonymousOption(anonymousVal, hasAnon)
	if !ok {
		return fgTriggerSeed{}, false
	}
	config := fgReadMinimums(filters, map[string]string{threshold.Filter: threshold.Key})
	if threshold.Actor != "" {
		config[threshold.Actor] = actor
	}
	if threshold.Tier {
		tier := filters["tier"]
		if tier == "" {
			tier = "any"
		}
		config["tier"] = tier
	}
	return fgTriggerSeed{Type: threshold.Type, Config: config}, true
}

func fgAnonymousOption(value string, present bool) (string, bool) {
	if !present {
		return "anyone", true
	}
	switch value {
	case "false":
		return "named", true
	case "true":
		return "anonymous", true
	default:
		return "", false
	}
}

func fgSubNode(kind string, filters map[string]string) (fgTriggerSeed, bool) {
	if kind != fgSubKinds["any"] && kind != fgSubKinds["resub"] {
		return fgTriggerSeed{}, false
	}
	resub := kind == fgSubKinds["resub"]
	if !fgOnlyFilters(filters, fgSubFilterNames(resub)) {
		return fgTriggerSeed{}, false
	}
	variant, ok := fgSubVariant(resub, filters)
	if !ok {
		return fgTriggerSeed{}, false
	}
	config := FlowConfig{"variant": variant, "tier": cmp.Or(filters["tier"], "any")}
	if resub {
		maps.Copy(config, fgReadMinimums(filters, fgSubMonths))
	}
	return fgTriggerSeed{Type: "twitch.sub", Config: config}, true
}

func fgSubFilterNames(resub bool) []string {
	if resub {
		return []string{"tier", "months", "streak"}
	}
	return []string{"tier", "is_gift"}
}

func fgSubVariant(resub bool, filters map[string]string) (string, bool) {
	if resub {
		return "resub", true
	}
	isGift, has := filters["is_gift"]
	return fgSubVariantFromFilter(isGift, has)
}

func fgEventNode(params map[string]any) (fgTriggerSeed, bool) {
	kind := fgStr(params["kind"])
	filters := fgFiltersOf(params["filters"])
	for nodeType, k := range fgFixedEventNodes {
		if k == kind {
			return fgFixedEventNode(nodeType, filters)
		}
	}
	if threshold, ok := fgThresholdFilters[kind]; ok {
		return fgThresholdNode(threshold, filters)
	}
	return fgSubNode(kind, filters)
}

var fgTriggerReaders = map[domain.TriggerType]func(map[string]any) (fgTriggerSeed, bool){
	domain.TriggerCountdown: func(params map[string]any) (fgTriggerSeed, bool) {
		return fgTriggerSeed{Type: "countdown.finished", Config: FlowConfig{"name": fgStr(params["name"])}}, true
	},
	domain.TriggerCommand: fgCommandNode,
	domain.TriggerEvent:   fgEventNode,
	domain.TriggerReward:  fgRewardNode,
	domain.TriggerTimer:   fgTimerNode,
	domain.TriggerManual: func(map[string]any) (fgTriggerSeed, bool) {
		return fgTriggerSeed{Type: "schedule.manual", Config: FlowConfig{}}, true
	},
}

func fgTriggerToNode(trigger domain.Trigger) (fgTriggerSeed, bool) {
	reader, ok := fgTriggerReaders[trigger.Type]
	if !ok {
		return fgTriggerSeed{}, false
	}
	params, _ := domain.DecodeParams[map[string]any](trigger.Params)
	return reader(params)
}
