// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/tmpl"
)

type fgValueKind string

const (
	fgValText         fgValueKind = "text"
	fgValNumber       fgValueKind = "number"
	fgValToggle       fgValueKind = "toggle"
	fgValLines        fgValueKind = "lines"
	fgValNumberOption fgValueKind = "numberOption"
	fgValConfirmation fgValueKind = "confirmation"
	fgValChange       fgValueKind = "change"
)

type fgFields map[string]fgValueKind

func fgMergeFields(base fgFields, extra fgFields) fgFields {
	out := make(fgFields, len(base)+len(extra))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

var fgTargetFields = fgFields{"who": fgValText, "user_id": fgValText, "login": fgValText}

var fgStreamFields = map[string]fgFields{
	"shoutout":       {"login": fgValText},
	"announce":       {"text": fgValText, "color": fgValText},
	"speak":          {"text": fgValText, "voice": fgValText, "style": fgValText},
	"timeout":        fgMergeFields(fgTargetFields, fgFields{"seconds": fgValNumber, "reason": fgValText}),
	"ban":            fgMergeFields(fgTargetFields, fgFields{"reason": fgValText}),
	"unban":          fgTargetFields,
	"poll":           {"title": fgValText, "choices": fgValLines, "seconds": fgValNumber},
	"poll_end":       {"status": fgValText},
	"prediction":     {"title": fgValText, "outcomes": fgValLines, "seconds": fgValNumber},
	"prediction_end": {"status": fgValText},
	"raid":           {"login": fgValText},
	"raid_cancel":    {},
	"mod":            fgMergeFields(fgTargetFields, fgFields{"on": fgValChange}),
	"vip":            fgMergeFields(fgTargetFields, fgFields{"on": fgValChange}),
	"points_add":     fgMergeFields(fgTargetFields, fgFields{"amount": fgValNumber}),
	"points_set":     fgMergeFields(fgTargetFields, fgFields{"amount": fgValNumber}),
	"chat_mode":      {"mode": fgValText, "on": fgValToggle},
	"clear_chat":     {},
	"delete_message": {},
	"pin":            {"text": fgValText},
	"ad_snooze":      {},
	"whisper":        {"login": fgValText, "text": fgValText},
	"unban_resolve":  {"status": fgValText, "resolution": fgValText},
	"commercial":     {"seconds": fgValNumberOption, "quiet": fgValConfirmation},
	"marker":         {"description": fgValText, "quiet": fgValConfirmation},
	"clip":           {"title": fgValText, "seconds": fgValNumber, "reply": fgValText, "quiet": fgValConfirmation},
}

var fgStreamInfoFields = map[string]string{"set_title": "title", "set_game": "game", "set_tags": "tags"}
var fgStreamInfoOrder = []string{"set_title", "set_game", "set_tags"}

const fgBrandedContent = "branded_content"

func fgNodeType(actionType string) string {
	if actionType == "points_add" {
		return "reply.points"
	}
	return "reply." + actionType
}

var fgChatModeValueFields = map[string]string{"slow": "wait", "followers": "followAge", "chat_delay": "delay"}

func fgChatModeValueField(mode any) (string, bool) {
	v, ok := fgChatModeValueFields[fgAnyToString(mode)]
	return v, ok
}

var fgStreamTargetNodes = func() map[string]bool {
	out := map[string]bool{}
	for actionType, fields := range fgStreamFields {
		if _, ok := fields["who"]; ok {
			out[fgNodeType(actionType)] = true
		}
	}
	return out
}()

func fgConfigKey(param string) string {
	switch param {
	case "user_id":
		return "userId"
	case "quiet":
		return "confirm"
	case "login":
		return "target"
	default:
		return param
	}
}

func fgUsesLegacyTarget(who any) bool { return who == nil || who == "login" }

func fgActiveFields(fields fgFields, who any) fgFields {
	if _, hasWho := fields["who"]; !hasWho || who == "user" {
		return fields
	}
	legacy := fgUsesLegacyTarget(who)
	out := fgFields{}
	for k, v := range fields {
		if k == "user_id" {
			continue
		}
		if k == "login" && !legacy {
			continue
		}
		out[k] = v
	}
	return out
}

func fgFieldConfigKey(param string, kind fgValueKind, who any) string {
	if kind == fgValChange {
		return "change"
	}
	if param == "login" && who == "user" {
		return "login"
	}
	return fgConfigKey(param)
}

func fgBool(v any) bool { b, _ := v.(bool); return b }

var fgLinesSplit = regexp.MustCompile(`\r?\n`)

func fgValueWrite(kind fgValueKind, value any) any {
	switch kind {
	case fgValNumber, fgValNumberOption:
		return fgNum(value)
	case fgValToggle:
		return fgBool(value)
	case fgValLines:
		out := []string{}
		for _, line := range fgLinesSplit.Split(fgStr(value), -1) {
			if strings.TrimSpace(line) != "" {
				out = append(out, line)
			}
		}
		return out
	case fgValConfirmation:
		return value == false
	case fgValChange:
		return value == "add"
	default:
		return fgStr(value)
	}
}

func fgValueRead(kind fgValueKind, value any) any {
	switch kind {
	case fgValNumber:
		return fgNum(value)
	case fgValToggle:
		return fgBool(value)
	case fgValLines:
		return fgJoinLines(value)
	case fgValNumberOption:
		return strconv.FormatFloat(fgNum(value), 'f', -1, 64)
	case fgValConfirmation:
		return value != true
	case fgValChange:
		return fgAddOrRemove(value == true)
	default:
		return fgStr(value)
	}
}

func fgAddOrRemove(add bool) string {
	if add {
		return "add"
	}
	return "remove"
}

func fgJoinLines(value any) string {
	arr, _ := value.([]any)
	lines := make([]string, len(arr))
	for i, v := range arr {
		lines[i] = fgStr(v)
	}
	return strings.Join(lines, "\n")
}

type fgStreamAdapter struct {
	write func(FlowConfig) map[string]any
	read  func(map[string]any) FlowConfig
}

func fgChatModeValue(config FlowConfig) any {
	key, ok := fgChatModeValueField(config["mode"])
	if !ok {
		return nil
	}
	if !fgBool(config["on"]) {
		return nil
	}
	return config[key]
}

func fgChatModeParams(config FlowConfig) map[string]any {
	value := fgChatModeValue(config)
	if value == nil {
		return map[string]any{}
	}
	return map[string]any{"value": fgNum(value)}
}

func fgChatModeConfig(params map[string]any) FlowConfig {
	if !fgBool(params["on"]) {
		return FlowConfig{"on": false}
	}
	key, ok := fgChatModeValueField(params["mode"])
	if !ok {
		return FlowConfig{}
	}
	value := fgNum(params["value"])
	switch key {
	case "wait":
		if value == 0 {
			value = 30
		}
		return FlowConfig{"wait": value}
	case "delay":
		if value == 0 {
			value = 2
		}
		return FlowConfig{"delay": strconv.FormatFloat(value, 'f', -1, 64)}
	default:
		return FlowConfig{key: value}
	}
}

var fgStreamAdapters = map[string]fgStreamAdapter{
	"announce": {read: func(params map[string]any) FlowConfig {
		color := fgStr(params["color"])
		if color == "" {
			color = "primary"
		}
		return FlowConfig{"color": color}
	}},
	"points_add": {
		write: func(config FlowConfig) map[string]any {
			if _, ok := config["amount"]; !ok {
				return map[string]any{}
			}
			return map[string]any{"amount": fgPointsAmount(config)}
		},
		read: func(params map[string]any) FlowConfig {
			amount := fgNum(params["amount"])
			change := "add"
			if amount < 0 {
				change = "take"
			}
			return FlowConfig{"change": change, "amount": math.Abs(amount)}
		},
	},
	"poll": {
		write: func(config FlowConfig) map[string]any {
			if !fgBool(config["extraVotes"]) {
				return map[string]any{}
			}
			ppv := config["pointsPerVote"]
			if ppv == nil {
				ppv = float64(100)
			}
			return map[string]any{"points_per_vote": fgNum(ppv)}
		},
		read: func(params map[string]any) FlowConfig {
			points := fgNum(params["points_per_vote"])
			if points > 0 {
				return FlowConfig{"extraVotes": true, "pointsPerVote": points}
			}
			return FlowConfig{"extraVotes": false}
		},
	},
	"prediction_end": {
		write: func(config FlowConfig) map[string]any {
			if fgStr(config["status"]) != "resolve" {
				return map[string]any{}
			}
			return map[string]any{"outcome": fgStr(config["outcome"])}
		},
		read: func(params map[string]any) FlowConfig {
			if params["status"] != "resolve" {
				return FlowConfig{}
			}
			outcome := fgStr(params["outcome"])
			if outcome == "" {
				outcome = fgAnyToString(params["winner"])
			}
			return FlowConfig{"outcome": outcome}
		},
	},
	"chat_mode": {write: fgChatModeParams, read: fgChatModeConfig},
}

func fgPointsChange(config FlowConfig) string {
	if fgStr(config["change"]) == "take" {
		return "take"
	}
	_, hasChange := config["change"]
	if !hasChange && fgNum(config["amount"]) < 0 {
		return "take"
	}
	return "add"
}

func fgPointsAmount(config FlowConfig) float64 {
	amount := math.Abs(fgNum(config["amount"]))
	if fgPointsChange(config) == "take" {
		return -amount
	}
	return amount
}

func fgStreamAction(actionType string, config FlowConfig) fgAction {
	fields := fgActiveFields(fgStreamFields[actionType], config["who"])
	params := map[string]any{}
	for key, kind := range fields {
		if v, ok := config[fgFieldConfigKey(key, kind, config["who"])]; ok {
			params[key] = fgValueWrite(kind, v)
		}
	}
	maps.Copy(params, fgAdapterWrite(actionType, config))
	return fgAction{Type: actionType, Params: params}
}

func fgAdapterWrite(actionType string, config FlowConfig) map[string]any {
	adapter, ok := fgStreamAdapters[actionType]
	if !ok || adapter.write == nil {
		return nil
	}
	return adapter.write(config)
}

func fgHasMultilineOption(value any) bool {
	arr, _ := value.([]any)
	return slices.ContainsFunc(arr, func(item any) bool { return strings.ContainsAny(fgStr(item), "\r\n") })
}

func fgHasMultilineField(fields fgFields, params map[string]any) bool {
	for key, kind := range fields {
		if kind == fgValLines && fgHasMultilineOption(params[key]) {
			return true
		}
	}
	return false
}

func fgStreamNode(actionType string, params map[string]any) (FlowConfig, bool) {
	fields := fgStreamFields[actionType]
	if fgHasMultilineField(fields, params) {
		return nil, false
	}
	config := FlowConfig{}
	for key, kind := range fgActiveFields(fields, params["who"]) {
		if _, present := params[key]; present || kind == fgValConfirmation {
			config[fgFieldConfigKey(key, kind, params["who"])] = fgValueRead(kind, params[key])
		}
	}
	if adapter, ok := fgStreamAdapters[actionType]; ok {
		maps.Copy(config, adapter.read(params))
	}
	return config, true
}

func fgStreamInfoActions(config FlowConfig) []fgAction {
	var actions []fgAction
	for _, actionType := range fgStreamInfoOrder {
		field := fgStreamInfoFields[actionType]
		value := strings.TrimSpace(fgStr(config[field]))
		if value != "" {
			actions = append(actions, fgAction{Type: actionType, Params: map[string]any{field: value}})
		}
	}
	branded := fgStr(config["branded"])
	if branded == "on" || branded == "off" {
		actions = append(actions, fgAction{Type: fgBrandedContent, Params: map[string]any{"on": branded == "on"}})
	}
	return actions
}

var fgLiteralTagPattern = regexp.MustCompile(`^[\p{L}\p{N}]{1,25}$`)

func fgInvalidLiteralTags(value any) bool {
	tags := fgStr(value)
	if tmpl.HasBrace(tags) {
		return false
	}
	var literals []string
	for _, p := range strings.Split(tags, ",") {
		literals = append(literals, strings.TrimSpace(p))
	}
	literals = slices.DeleteFunc(literals, func(p string) bool { return p == "" })
	return len(literals) > 10 || slices.ContainsFunc(literals, func(tag string) bool { return !fgLiteralTagPattern.MatchString(tag) })
}

func fgStreamInfoType(actionType string) bool {
	if actionType == fgBrandedContent {
		return true
	}
	_, ok := fgStreamInfoFields[actionType]
	return ok
}

func fgStreamInfoField(action domain.Action) FlowConfig {
	params, _ := domain.DecodeParams[map[string]any](action.Params)
	if action.Type == fgBrandedContent {
		branded := "off"
		if fgBool(params["on"]) {
			branded = "on"
		}
		return FlowConfig{"branded": branded}
	}
	field := fgStreamInfoFields[action.Type]
	return FlowConfig{field: fgStr(params[field])}
}

func fgActionDisabled(action domain.Action) bool { return action.Enabled != nil && !*action.Enabled }

func fgStreamInfoRun(actions []domain.Action, start int) (FlowConfig, int, bool) {
	first := actions[start]
	if !fgStreamInfoType(first.Type) {
		return nil, 0, false
	}
	config := FlowConfig{"branded": "keep"}
	seen := map[string]bool{}
	disabled := fgActionDisabled(first)
	end := start
	for ; end < len(actions); end++ {
		action := actions[end]
		if !fgStreamInfoType(action.Type) || seen[action.Type] {
			break
		}
		if fgActionDisabled(action) != disabled {
			break
		}
		for k, v := range fgStreamInfoField(action) {
			config[k] = v
		}
		seen[action.Type] = true
	}
	return config, end, true
}

var fgStreamActionWriters = func() map[string]func(FlowConfig) fgAction {
	out := map[string]func(FlowConfig) fgAction{}
	for actionType := range fgStreamFields {
		at := actionType
		out[fgNodeType(at)] = func(config FlowConfig) fgAction { return fgStreamAction(at, config) }
	}
	return out
}()

var fgStreamActionReaders = func() map[string]func(map[string]any) (FlowConfig, bool) {
	out := map[string]func(map[string]any) (FlowConfig, bool){}
	for actionType := range fgStreamFields {
		at := actionType
		out[at] = func(params map[string]any) (FlowConfig, bool) { return fgStreamNode(at, params) }
	}
	return out
}()
