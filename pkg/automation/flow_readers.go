// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"math"
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
)

type fgNodeSeed struct {
	Type   string
	Config FlowConfig
}

func fgStringsOf(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, len(arr))
	for i, item := range arr {
		out[i] = fgStr(item)
	}
	return out
}

var fgCmpOps = map[string]bool{"eq": true, "ne": true, "gt": true, "gte": true, "lt": true, "lte": true}

func fgCooldownNode(params map[string]any) fgNodeSeed {
	config := fgTimeLeftConfig(params)
	config["channelSeconds"] = fgNum(params["global_s"])
	config["viewerSeconds"] = fgNum(params["user_s"])
	if name := fgStr(params["name"]); name != "" {
		config["name"] = name
	}
	return fgNodeSeed{Type: "cond.cooldown", Config: config}
}

func fgUserEntries(params map[string]any, mode string) []string {
	ids := fgStringsOf(params[mode+"_ids"])
	logins := fgStringsOf(params[mode])
	out := make([]string, 0, len(ids)+len(logins))
	for _, id := range ids {
		out = append(out, id+":")
	}
	for _, login := range logins {
		out = append(out, ":"+login)
	}
	return out
}

func fgUserNode(params map[string]any) (fgNodeSeed, bool) {
	allowed := fgUserEntries(params, "allow")
	denied := fgUserEntries(params, "deny")
	if len(allowed) > 0 && len(denied) > 0 {
		return fgNodeSeed{}, false
	}
	if len(allowed) == 1 && allowed[0] == ":"+SetupLogin {
		return fgNodeSeed{Type: "cond.user", Config: FlowConfig{"login": SetupLogin, "mode": "only"}}, true
	}
	list, mode := allowed, "only"
	if len(denied) > 0 {
		list, mode = denied, "except"
	}
	users := strings.Join(list, ",")
	if users == "" {
		return fgNodeSeed{}, false
	}
	return fgNodeSeed{Type: "cond.user", Config: FlowConfig{"mode": mode, "users": users}}, true
}

func fgCategoryNode(params map[string]any) (fgNodeSeed, bool) {
	allow := fgStringsOf(params["allow"])
	deny := fgStringsOf(params["deny"])
	if len(allow) > 0 && len(deny) > 0 {
		return fgNodeSeed{}, false
	}
	games, mode := allow, "allow"
	if len(deny) > 0 {
		games, mode = deny, "deny"
	}
	for _, g := range games {
		if strings.Contains(g, ",") {
			return fgNodeSeed{}, false
		}
	}
	return fgNodeSeed{Type: "cond.category", Config: FlowConfig{"mode": mode, "games": strings.Join(games, ", ")}}, true
}

var fgCompareOps = map[string]bool{"eq": true, "ne": true, "gt": true, "gte": true, "lt": true, "lte": true, "contains": true, "starts": true}

func fgCompareNode(params map[string]any) (fgNodeSeed, bool) {
	op := fgStr(params["op"])
	if !fgCompareOps[op] {
		return fgNodeSeed{}, false
	}
	config := FlowConfig{"left": fgStr(params["left"]), "op": op, "right": fgStr(params["right"]), "matchCase": params["ignore_case"] != true}
	return fgNodeSeed{Type: "cond.compare", Config: config}, true
}

func fgVarConfig(params map[string]any) FlowConfig {
	return FlowConfig{"scope": fgStr(params["scope"]), "name": fgStr(params["name"])}
}

func fgVarConditionNode(params map[string]any) fgNodeSeed {
	op := fgStr(params["op"])
	config := fgVarConfig(params)
	config["op"] = op
	if fgVarOpsWithValue[op] {
		config["value"] = fgStr(params["value"])
	}
	return fgNodeSeed{Type: "cond.var", Config: config}
}

var fgSimpleConditionReaders = map[string]func(map[string]any) (fgNodeSeed, bool){
	"live": func(params map[string]any) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "cond.live", Config: FlowConfig{"state": fgStr(params["state"])}}, true
	},
	"category": fgCategoryNode,
	"arg_regex": func(params map[string]any) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "cond.pattern", Config: FlowConfig{"pattern": fgStr(params["pattern"])}}, true
	},
	"follow": func(params map[string]any) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "cond.follow", Config: FlowConfig{"minDays": fgNum(params["min_days"])}}, true
	},
	"account_age": func(params map[string]any) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "cond.accountAge", Config: FlowConfig{"minDays": fgNum(params["min_days"])}}, true
	},
}

func fgLoyaltyConditionNode(conditionType string, params map[string]any) (fgNodeSeed, bool) {
	if conditionType != "points" && conditionType != "counter" {
		return fgNodeSeed{}, false
	}
	op := fgStr(params["op"])
	if !fgCmpOps[op] {
		return fgNodeSeed{}, false
	}
	config := FlowConfig{"op": op, "value": fgNum(params["value"])}
	if conditionType == "counter" {
		config["counter"] = fgStr(params["name"])
	}
	return fgNodeSeed{Type: "cond." + conditionType, Config: config}, true
}

func fgConditionToNode(condition domain.Condition) (fgNodeSeed, bool) {
	params, _ := domain.DecodeParams[map[string]any](condition.Params)
	switch condition.Type {
	case "var":
		return fgVarConditionNode(params), true
	case "compare":
		return fgCompareNode(params)
	case "users":
		return fgUserNode(params)
	case "perm":
		return fgNodeSeed{Type: "cond.role", Config: FlowConfig{"level": fgStr(params["level"])}}, true
	case "chance":
		return fgNodeSeed{Type: "cond.chance", Config: FlowConfig{"percent": fgNum(params["percent"])}}, true
	case "cooldown":
		return fgCooldownNode(params), true
	}
	if reader, ok := fgSimpleConditionReaders[condition.Type]; ok {
		return reader(params)
	}
	return fgLoyaltyConditionNode(condition.Type, params)
}

func fgLightConfigOf(params map[string]any) FlowConfig {
	config := FlowConfig{"device": fgStr(params["device"]), "sku": fgStr(params["sku"])}
	if provider := fgStr(params["provider"]); provider != "" {
		config["provider"] = provider
	}
	if dn := fgStr(params["device_name"]); dn != "" {
		config["deviceName"] = dn
	}
	extra := fgStringsOf(params["extra_lights"])
	if len(extra) > 0 {
		config["extraLights"] = strings.Join(extra, ",")
	}
	config["liveOnly"] = params["any_time"] != true
	return config
}

const fgMaxSafeInteger = 9007199254740991

func fgDerivedSceneID(instance, value string) string {
	if instance == "" || value == "" {
		return ""
	}
	var parsed any
	if err := codec.UnmarshalFromString(value, &parsed); err != nil {
		return ""
	}
	ids, ok := fgSceneIDs(parsed)
	if !ok {
		return ""
	}
	parts := []string{instance}
	for _, id := range ids {
		if !fgSafeID(id) {
			return ""
		}
		parts = append(parts, strconv.FormatFloat(id, 'f', -1, 64))
	}
	return strings.Join(parts, ":")
}

func fgSafeID(id float64) bool {
	return id >= 0 && id == math.Trunc(id) && id <= fgMaxSafeInteger
}

func fgSceneIDs(parsed any) ([]float64, bool) {
	switch v := parsed.(type) {
	case float64:
		return []float64{v}, true
	case map[string]any:
		paramID, numericParam := v["paramId"].(float64)
		id, numericID := v["id"].(float64)
		return []float64{paramID, id}, numericParam && numericID
	}
	return nil, false
}

func fgSceneConfigOf(params map[string]any) FlowConfig {
	instance := fgStr(params["scene_instance"])
	value := fgStr(params["scene_value"])
	sceneID := fgStr(params["scene_id"])
	if sceneID == "" {
		sceneID = fgDerivedSceneID(instance, value)
	}
	scene := FlowConfig{"scene": sceneID, "sceneType": fgStr(params["scene_type"]), "sceneInstance": instance, "sceneValue": value}
	if n := fgStr(params["scene_name"]); n != "" {
		scene["sceneName"] = n
	}
	return scene
}

var fgLightModeReaders = map[string]func(map[string]any) FlowConfig{
	"color": func(params map[string]any) FlowConfig { return FlowConfig{"color": fgStr(params["color"])} },
	"scene": fgSceneConfigOf,
	"white": func(params map[string]any) FlowConfig {
		if k, ok := params["kelvin"].(float64); ok {
			return FlowConfig{"kelvin": k}
		}
		return FlowConfig{}
	},
	"on":  func(map[string]any) FlowConfig { return FlowConfig{} },
	"off": func(map[string]any) FlowConfig { return FlowConfig{} },
}

func fgLightsNode(params map[string]any) (fgNodeSeed, bool) {
	mode := fgStr(params["mode"])
	if mode == "" {
		mode = "color"
	}
	readMode, ok := fgLightModeReaders[mode]
	if !ok {
		return fgNodeSeed{}, false
	}
	config := fgLightConfigOf(params)
	config["mode"] = mode
	for k, v := range readMode(params) {
		config[k] = v
	}
	for _, pair := range fgLightOptionFields {
		if v, ok := params[pair[0]].(float64); ok {
			config[pair[1]] = v
		}
	}
	return fgNodeSeed{Type: "reply.lights", Config: config}, true
}

func fgTextNode(params map[string]any) (fgNodeSeed, bool) {
	return fgNodeSeed{Type: "reply.text", Config: FlowConfig{
		"op": fgStr(params["op"]), "input": fgStr(params["input"]), "arg1": fgStr(params["arg1"]), "arg2": fgStr(params["arg2"]), "saveAs": fgStr(params["save_as"]),
	}}, true
}

func fgVariableNode(params map[string]any, change string) (fgNodeSeed, bool) {
	config := fgVarConfig(params)
	config["do"] = change
	config["amount"] = float64(1)
	if change == "set" {
		config["value"] = fgStr(params["value"])
		return fgNodeSeed{Type: "reply.var", Config: config}, true
	}
	if change == "forget" {
		return fgNodeSeed{Type: "reply.var", Config: config}, true
	}
	amount := fgNum(params["amount"])
	do := "add"
	if amount < 0 {
		do = "subtract"
	}
	config["do"] = do
	config["amount"] = math.Abs(amount)
	return fgNodeSeed{Type: "reply.var", Config: config}, true
}

func fgRewardEnabledChoice(value any) string {
	b, ok := value.(bool)
	if !ok {
		return "keep"
	}
	for key, ptr := range fgRewardEnabledChoices {
		if ptr != nil && *ptr == b {
			return key
		}
	}
	return "keep"
}

func fgRewardPausedChoice(value any) string {
	b, ok := value.(bool)
	if !ok {
		return "keep"
	}
	for key, v := range fgRewardPausedChoices {
		if v == b {
			return key
		}
	}
	return "keep"
}

func fgRewardUpdateNode(params map[string]any) (fgNodeSeed, bool) {
	config := FlowConfig{
		"reward": fgStr(params["reward_id"]), "setEnabled": fgRewardEnabledChoice(params["enabled"]),
		"reset": params["reset_on_stream_end"] == true, "paused": fgRewardPausedChoice(params["paused"]),
	}
	if cost, ok := params["cost"].(float64); ok {
		config["cost"] = cost
	}
	if cd, ok := params["cooldown_s"].(float64); ok {
		config["cooldown"] = cd
	}
	return fgNodeSeed{Type: "reply.reward_update", Config: config}, true
}

func fgHTTPGetNode(params map[string]any) (fgNodeSeed, bool) {
	jp := fgStringsOf(params["json_path"])
	return fgNodeSeed{Type: "reply.http_get", Config: FlowConfig{
		"url": fgStr(params["url"]), "jsonPath": strings.Join(jp, fgJSONPathSeparator), "saveAs": fgStr(params["save_as"]),
	}}, true
}

func fgHTTPPostNode(params map[string]any) (fgNodeSeed, bool) {
	return fgNodeSeed{Type: "reply.http_post", Config: FlowConfig{"url": fgStr(params["url"]), "body": fgStr(params["body"]), "saveAs": fgStr(params["save_as"])}}, true
}

func fgPointsSpendNode(params map[string]any) (fgNodeSeed, bool) {
	return fgNodeSeed{Type: "reply.points_spend", Config: FlowConfig{"amount": fgNum(params["amount"])}}, true
}

var fgAPIReaders = map[string]func(map[string]any) (fgNodeSeed, bool){
	"http_get": fgHTTPGetNode, "http_post": fgHTTPPostNode, "points_spend": fgPointsSpendNode,
}

func fgChatNode(params map[string]any, action domain.Action) (fgNodeSeed, bool) {
	if fgIsSetupRunPlaceholder(action) {
		return fgNodeSeed{Type: "reply.run", Config: FlowConfig{"automationId": setupRunTarget}}, true
	}
	return fgNodeSeed{Type: "reply.chat", Config: FlowConfig{"message": fgStr(params["text"]), "reply": "off"}}, true
}

func fgReplyNode(params map[string]any) (fgNodeSeed, bool) {
	reply := "mention"
	if params["thread"] == true {
		reply = "thread"
	}
	return fgNodeSeed{Type: "reply.chat", Config: FlowConfig{"message": fgStr(params["text"]), "reply": reply}}, true
}

func fgCounterNode(params map[string]any, change string) (fgNodeSeed, bool) {
	field := "value"
	if change == "add" {
		field = "amount"
	}
	value := fgNum(params[field])
	if field == "amount" && value == 0 {
		return fgNodeSeed{}, false
	}
	return fgNodeSeed{Type: "reply.counter", Config: FlowConfig{"counter": fgStr(params["name"]), "change": change, field: value}}, true
}

func fgCooldownAddNode(params map[string]any) (fgNodeSeed, bool) {
	config := FlowConfig{"name": fgStr(params["name"]), "seconds": fgNum(params["seconds"])}
	if per := fgNum(params["per"]); per > 0 {
		config["per"] = per
	}
	return fgNodeSeed{Type: "reply.cooldown_add", Config: config}, true
}

func fgCountdownAddNode(params map[string]any) (fgNodeSeed, bool) {
	seed, ok := fgCooldownAddNode(params)
	seed.Type = "reply.countdown_add"
	return seed, ok
}

func fgNamedTimerNode(actionType string, params map[string]any) (fgNodeSeed, bool) {
	return fgNodeSeed{Type: "reply." + actionType, Config: FlowConfig{"name": fgStr(params["name"])}}, true
}

var fgActionReaders = func() map[string]func(map[string]any, domain.Action) (fgNodeSeed, bool) {
	out := map[string]func(map[string]any, domain.Action) (fgNodeSeed, bool){}
	for actionType, read := range fgStreamActionReaders {
		r := read
		nt := fgNodeType(actionType)
		out[actionType] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
			config, ok := r(params)
			if !ok {
				return fgNodeSeed{}, false
			}
			return fgNodeSeed{Type: nt, Config: config}, true
		}
	}
	out["chat"] = fgChatNode
	out["reply"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgReplyNode(params) }
	out["lights"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgLightsNode(params) }
	out["counter_add"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgCounterNode(params, "add") }
	out["delay"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "reply.wait", Config: FlowConfig{"seconds": fgNum(params["ms"]) / 1000}}, true
	}
	out["var_set"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgVariableNode(params, "set") }
	out["var_add"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgVariableNode(params, "add") }
	out["var_delete"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		return fgVariableNode(params, "forget")
	}
	out["text"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgTextNode(params) }
	out["math"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "reply.math", Config: FlowConfig{"expression": fgStr(params["expression"]), "saveAs": fgStr(params["save_as"])}}, true
	}
	out["reward_update"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgRewardUpdateNode(params) }
	out["countdown_start"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		config := fgTimeLeftConfig(params)
		config["name"] = fgStr(params["name"])
		config["seconds"] = fgNum(params["seconds"])
		return fgNodeSeed{Type: "reply.countdown_start", Config: config}, true
	}
	out["countdown_add"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgCountdownAddNode(params) }
	out["cooldown_add"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgCooldownAddNode(params) }
	out["stop"] = func(map[string]any, domain.Action) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "reply.stop", Config: FlowConfig{}}, true
	}
	out["run"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "reply.run", Config: FlowConfig{"automationId": fgStr(params["automation_id"])}}, true
	}
	out["counter_set"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) { return fgCounterNode(params, "set") }
	out["redemption"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		return fgNodeSeed{Type: "reply.redemption", Config: FlowConfig{"result": fgStr(params["status"])}}, true
	}
	out["countdown_stop"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		return fgNamedTimerNode("countdown_stop", params)
	}
	out["cooldown_reset"] = func(params map[string]any, _ domain.Action) (fgNodeSeed, bool) {
		return fgNamedTimerNode("cooldown_reset", params)
	}
	return out
}()

func fgActionToNode(action domain.Action) (fgNodeSeed, bool) {
	reader, ok := fgActionReaders[action.Type]
	if !ok {
		return fgNodeSeed{}, false
	}
	params, _ := domain.DecodeParams[map[string]any](action.Params)
	return reader(params, action)
}
