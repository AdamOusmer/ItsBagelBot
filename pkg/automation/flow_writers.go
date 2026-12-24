// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"regexp"
	"strings"
)

func fgChatAction(config FlowConfig) []fgAction {
	text := fgStr(config["message"])
	if fgStr(config["reply"]) == "thread" {
		return []fgAction{{Type: "reply", Params: map[string]any{"text": text, "thread": true}}}
	}
	t := "chat"
	if fgStr(config["reply"]) == "mention" {
		t = "reply"
	}
	return []fgAction{{Type: t, Params: map[string]any{"text": text}}}
}

func fgTextAction(config FlowConfig) []fgAction {
	op := fgTextOp(config)
	operand := func(key string) string {
		if fgTextFieldUsed(key, op) {
			return fgStr(config[key])
		}
		return ""
	}
	return []fgAction{{Type: "text", Params: map[string]any{
		"op": op, "input": fgStr(config["input"]), "arg1": operand("arg1"), "arg2": operand("arg2"), "save_as": fgRecipeName(config["saveAs"]),
	}}}
}

func fgVariableAction(config FlowConfig) []fgAction {
	params := fgVarIdentity(config)
	t := fgVariableActionType(config)
	if t == "var_delete" {
		return []fgAction{{Type: t, Params: params}}
	}
	if t == "var_set" {
		params["value"] = fgStr(config["value"])
		return []fgAction{{Type: t, Params: params}}
	}
	amount := fgNum(config["amount"])
	if fgStr(config["do"]) == "subtract" {
		amount = -amount
	}
	params["amount"] = amount
	return []fgAction{{Type: t, Params: params}}
}

func fgRewardUpdateAction(config FlowConfig) []fgAction {
	var cost any
	if strings.TrimSpace(fgAnyToString(config["cost"])) != "" {
		cost = fgNum(config["cost"])
	}
	params := map[string]any{
		"reward_id": fgStr(config["reward"]), "enabled": fgRewardEnabledChoices[fgStr(config["setEnabled"])],
		"cost": cost, "reset_on_stream_end": config["reset"] == true,
	}
	if paused, ok := fgRewardPausedChoices[fgStr(config["paused"])]; ok {
		params["paused"] = paused
	}
	if strings.TrimSpace(fgAnyToString(config["cooldown"])) != "" {
		params["cooldown_s"] = fgNum(config["cooldown"])
	}
	return []fgAction{{Type: "reward_update", Params: params}}
}

func fgCounterAction(config FlowConfig) []fgAction {
	name := fgStr(config["counter"])
	if fgStr(config["change"]) == "set" {
		return []fgAction{{Type: "counter_set", Params: map[string]any{"name": name, "value": fgNum(config["value"])}}}
	}
	var amount float64
	if _, hasChange := config["change"]; !hasChange {
		amountVal := config["amount"]
		if amountVal == nil {
			amountVal = float64(1)
		}
		amount = fgNum(amountVal)
	} else {
		amount = fgNum(config["amount"])
	}
	return []fgAction{{Type: "counter_add", Params: map[string]any{"name": name, "amount": amount}}}
}

func fgCooldownAddAction(config FlowConfig) []fgAction {
	params := map[string]any{"name": fgRecipeName(config["name"]), "seconds": fgNum(config["seconds"])}
	if per := fgNum(config["per"]); per > 0 {
		params["per"] = per
	}
	return []fgAction{{Type: "cooldown_add", Params: params}}
}

func fgCountdownAddAction(config FlowConfig) []fgAction {
	out := fgCooldownAddAction(config)
	out[0].Type = "countdown_add"
	return out
}

func fgRunAction(config FlowConfig) []fgAction {
	id := fgStr(config["automationId"])
	if id == setupRunTarget {
		return []fgAction{fgSetupRunPlaceholder()}
	}
	return []fgAction{{Type: "run", Params: map[string]any{"automation_id": id}}}
}

func fgNamedTimerAction(actionType string, config FlowConfig) []fgAction {
	return []fgAction{{Type: actionType, Params: map[string]any{"name": fgRecipeName(config["name"])}}}
}

const fgDefaultLightColor = "#ffffff"
const fgDefaultLightKelvin = 4000

func fgLightParams(config FlowConfig) map[string]any {
	params := map[string]any{"device": fgStr(config["device"]), "sku": fgStr(config["sku"])}
	if provider := fgStr(config["provider"]); provider != "" {
		params["provider"] = provider
	}
	if dn := fgStr(config["deviceName"]); dn != "" {
		params["device_name"] = dn
	}
	extra := fgFlowList(config["extraLights"])
	if len(extra) > 0 {
		params["extra_lights"] = extra
	}
	if on, ok := config["liveOnly"].(bool); ok && !on {
		params["any_time"] = true
	}
	return params
}

func fgSceneParams(config FlowConfig) map[string]any {
	picked := fgStr(config["scene"]) != ""
	keep := func(key string) string {
		if picked {
			return fgStr(config[key])
		}
		return ""
	}
	scene := map[string]any{
		"scene_id": fgStr(config["scene"]), "scene_type": keep("sceneType"),
		"scene_instance": keep("sceneInstance"), "scene_value": keep("sceneValue"),
	}
	if n := keep("sceneName"); n != "" {
		scene["scene_name"] = n
	}
	return scene
}

var fgLightModeWriters = map[string]func(FlowConfig) map[string]any{
	"color": func(config FlowConfig) map[string]any {
		c := fgStr(config["color"])
		if c == "" {
			c = fgDefaultLightColor
		}
		return map[string]any{"color": c}
	},
	"scene": fgSceneParams,
	"white": func(config FlowConfig) map[string]any {
		if strings.TrimSpace(fgAnyToString(config["kelvin"])) == "" {
			return map[string]any{"kelvin": float64(fgDefaultLightKelvin)}
		}
		return map[string]any{"kelvin": fgNum(config["kelvin"])}
	},
	"on":  func(FlowConfig) map[string]any { return map[string]any{} },
	"off": func(FlowConfig) map[string]any { return map[string]any{} },
}

func fgLightsAction(config FlowConfig) []fgAction {
	mode, ok := config["mode"].(string)
	if !ok {
		mode = "color"
	}
	params := fgLightParams(config)
	params["mode"] = mode
	if writer, ok := fgLightModeWriters[mode]; ok {
		for k, v := range writer(config) {
			params[k] = v
		}
	}
	brightness := fgNum(config["brightness"])
	hold := fgNum(config["holdS"])
	if mode != "off" && brightness != 0 {
		params["brightness"] = brightness
	}
	if hold > 0 {
		params["hold_s"] = hold
	}
	return []fgAction{{Type: "lights", Params: params}}
}

var fgActionWriters = func() map[string]func(FlowConfig) []fgAction {
	out := map[string]func(FlowConfig) []fgAction{}
	for nodeType, write := range fgStreamActionWriters {
		w := write
		out[nodeType] = func(config FlowConfig) []fgAction { return []fgAction{w(config)} }
	}
	out["reply.chat"] = fgChatAction
	out["reply.reply"] = func(config FlowConfig) []fgAction {
		return []fgAction{{Type: "reply", Params: map[string]any{"text": fgStr(config["text"])}}}
	}
	out["reply.lights"] = fgLightsAction
	out["reply.counter"] = fgCounterAction
	out["reply.wait"] = func(config FlowConfig) []fgAction {
		ms := int64(fgNum(config["seconds"])*1000 + 0.5)
		return []fgAction{{Type: "delay", Params: map[string]any{"ms": ms}}}
	}
	out["reply.var"] = fgVariableAction
	out["reply.text"] = fgTextAction
	out["reply.math"] = func(config FlowConfig) []fgAction {
		return []fgAction{{Type: "math", Params: map[string]any{"expression": fgStr(config["expression"]), "save_as": fgRecipeName(config["saveAs"])}}}
	}
	out["reply.reward_update"] = fgRewardUpdateAction
	out["reply.countdown_start"] = func(config FlowConfig) []fgAction {
		params := fgTimeLeftParams(config)
		params["name"] = fgRecipeName(config["name"])
		params["seconds"] = fgNum(config["seconds"])
		return []fgAction{{Type: "countdown_start", Params: params}}
	}
	out["reply.countdown_add"] = fgCountdownAddAction
	out["reply.cooldown_add"] = fgCooldownAddAction
	out["reply.stream_info"] = fgStreamInfoActions
	out["reply.stop"] = func(FlowConfig) []fgAction { return []fgAction{{Type: "stop"}} }
	out["reply.run"] = fgRunAction
	out["reply.redemption"] = func(config FlowConfig) []fgAction {
		status := fgStr(config["result"])
		if status == "" {
			status = "fulfill"
		}
		return []fgAction{{Type: "redemption", Params: map[string]any{"status": status}}}
	}
	out["reply.countdown_stop"] = func(config FlowConfig) []fgAction { return fgNamedTimerAction("countdown_stop", config) }
	out["reply.cooldown_reset"] = func(config FlowConfig) []fgAction { return fgNamedTimerAction("cooldown_reset", config) }
	return out
}()

var fgBracketDigits = regexp.MustCompile(`^\d+$`)
var fgBracketDouble = regexp.MustCompile(`^"[A-Za-z0-9_-]+"$`)
var fgBracketSingle = regexp.MustCompile(`^'[A-Za-z0-9_-]+'$`)

func fgValidBracketSegment(seg string) bool {
	return fgBracketDigits.MatchString(seg) || fgBracketDouble.MatchString(seg) || fgBracketSingle.MatchString(seg)
}

func fgUnquoteBracketSegment(seg string) string {
	return strings.NewReplacer(`"`, "", `'`, "").Replace(seg)
}

func fgJSONPathBracketsToDots(path string) string {
	var out strings.Builder
	i := 0
	for i < len(path) {
		if seg, after, ok := fgBracketAt(path, i); ok {
			out.WriteByte('.')
			out.WriteString(fgUnquoteBracketSegment(seg))
			i = after
			continue
		}
		out.WriteByte(path[i])
		i++
	}
	return out.String()
}

func fgBracketAt(path string, i int) (string, int, bool) {
	if path[i] != '[' {
		return "", 0, false
	}
	end := strings.IndexByte(path[i:], ']')
	if end < 0 {
		return "", 0, false
	}
	seg := path[i+1 : i+end]
	after := i + end + 1
	validEnd := after == len(path) || path[after] == '.' || path[after] == '['
	return seg, after, validEnd && fgValidBracketSegment(seg)
}

func fgJSONPathOf(config FlowConfig) ([]string, bool) {
	path := fgJSONPathBracketsToDots(strings.TrimSpace(fgStr(config["jsonPath"])))
	var segments []string
	for _, s := range strings.Split(path, fgJSONPathSeparator) {
		if s != "" {
			segments = append(segments, s)
		}
	}
	if len(segments) > 0 {
		return segments, true
	}
	return nil, false
}

func fgHTTPGetAction(config FlowConfig) fgAction {
	params := map[string]any{"url": fgStr(config["url"])}
	if jp, ok := fgJSONPathOf(config); ok {
		params["json_path"] = jp
	}
	if sa := fgRecipeName(config["saveAs"]); sa != "" {
		params["save_as"] = sa
	}
	return fgAction{Type: "http_get", Params: params}
}

func fgHTTPPostAction(config FlowConfig) fgAction {
	params := map[string]any{"url": fgStr(config["url"])}
	if b := fgStr(config["body"]); b != "" {
		params["body"] = b
	}
	if sa := fgRecipeName(config["saveAs"]); sa != "" {
		params["save_as"] = sa
	}
	return fgAction{Type: "http_post", Params: params}
}

func fgPointsSpendAction(config FlowConfig) fgAction {
	return fgAction{Type: "points_spend", Params: map[string]any{"amount": fgNum(config["amount"])}}
}

var fgAPIWriters = map[string]func(FlowConfig) fgAction{
	"reply.http_get": fgHTTPGetAction, "reply.http_post": fgHTTPPostAction, "reply.points_spend": fgPointsSpendAction,
}

func fgUserCondition(config FlowConfig) fgCondition {
	if fgAwaitingUser(config) {
		return fgCondition{Type: "users", Params: map[string]any{"allow": []string{SetupLogin}}}
	}
	viewers := fgViewerList(config)
	ids := make([]string, len(viewers))
	for i, v := range viewers {
		ids[i] = v.ID
	}
	key := "allow_ids"
	if fgStr(config["mode"]) == "except" {
		key = "deny_ids"
	}
	return fgCondition{Type: "users", Params: map[string]any{key: ids}}
}

func fgLoyaltyComparison(config FlowConfig) map[string]any {
	op := fgStr(config["op"])
	if op == "" {
		op = "gte"
	}
	return map[string]any{"op": op, "value": fgNum(config["value"])}
}

func fgCooldownConditionAction(config FlowConfig) fgCondition {
	windows := fgCooldownWindowsOf(config)
	name := ""
	if fgCanNameCooldown(windows) {
		name = strings.TrimSpace(fgStr(config["name"]))
	}
	params := fgTimeLeftParams(config)
	if windows.ChannelSeconds != 0 {
		params["global_s"] = windows.ChannelSeconds
	}
	if windows.ViewerSeconds != 0 {
		params["user_s"] = windows.ViewerSeconds
	}
	if name != "" {
		params["name"] = name
	}
	return fgCondition{Type: "cooldown", Params: params}
}

var fgConditionWriters = map[string]func(FlowConfig) fgCondition{
	"cond.compare": func(config FlowConfig) fgCondition {
		op := fgStr(config["op"])
		if op == "" {
			op = "gte"
		}
		params := map[string]any{"left": fgStr(config["left"]), "op": op, "right": fgStr(config["right"])}
		if matchCase, ok := config["matchCase"].(bool); ok && !matchCase {
			params["ignore_case"] = true
		}
		return fgCondition{Type: "compare", Params: params}
	},
	"cond.role": func(config FlowConfig) fgCondition {
		level := fgStr(config["level"])
		if level == "" {
			level = "everyone"
		}
		return fgCondition{Type: "perm", Params: map[string]any{"level": level}}
	},
	"cond.chance": func(config FlowConfig) fgCondition {
		return fgCondition{Type: "chance", Params: map[string]any{"percent": fgNum(config["percent"])}}
	},
	"cond.var": func(config FlowConfig) fgCondition {
		op := fgVarConditionOp(config)
		params := fgVarIdentity(config)
		params["op"] = op
		if fgVarOpsWithValue[op] {
			params["value"] = fgStr(config["value"])
		}
		return fgCondition{Type: "var", Params: params}
	},
	"cond.user":     fgUserCondition,
	"cond.cooldown": fgCooldownConditionAction,
	"cond.live": func(config FlowConfig) fgCondition {
		state := fgStr(config["state"])
		if state == "" {
			state = "live"
		}
		return fgCondition{Type: "live", Params: map[string]any{"state": state}}
	},
	"cond.category": func(config FlowConfig) fgCondition {
		key := "allow"
		if fgStr(config["mode"]) == "deny" {
			key = "deny"
		}
		return fgCondition{Type: "category", Params: map[string]any{key: fgFlowList(config["games"])}}
	},
	"cond.pattern": func(config FlowConfig) fgCondition {
		return fgCondition{Type: "arg_regex", Params: map[string]any{"pattern": fgStr(config["pattern"])}}
	},
	"cond.follow": func(config FlowConfig) fgCondition {
		return fgCondition{Type: "follow", Params: map[string]any{"min_days": fgNum(config["minDays"])}}
	},
	"cond.accountAge": func(config FlowConfig) fgCondition {
		minDays := config["minDays"]
		if minDays == nil {
			minDays = float64(7)
		}
		return fgCondition{Type: "account_age", Params: map[string]any{"min_days": fgNum(minDays)}}
	},
	"cond.points": func(config FlowConfig) fgCondition {
		return fgCondition{Type: "points", Params: fgLoyaltyComparison(config)}
	},
	"cond.counter": func(config FlowConfig) fgCondition {
		params := fgLoyaltyComparison(config)
		params["name"] = fgStr(config["counter"])
		return fgCondition{Type: "counter", Params: params}
	},
}

var fgNodePorts = map[string]func(FlowNode) []string{
	fgLoopType: func(FlowNode) []string { return fgLoopPorts },
	fgRandomType: func(node FlowNode) []string {
		paths := fgActiveRandomPaths(node.Config)
		ids := make([]string, len(paths))
		for i, p := range paths {
			ids[i] = p.ID
		}
		return ids
	},
}

func fgOutputPorts(node FlowNode) []string {
	if node.isCondition() {
		return fgCheckPorts
	}
	if portsFn, ok := fgNodePorts[node.Type]; ok {
		return portsFn(node)
	}
	if writer, ok := fgAPIWriters[node.Type]; ok {
		ports := fgAPIPortsTable[writer(FlowConfig{}).Type]
		return []string{ports[0], ports[1]}
	}
	return []string{"next"}
}
