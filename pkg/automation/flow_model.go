// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

type FlowConfig map[string]any

type FlowNode struct {
	ID     string     `json:"id"`
	Type   string     `json:"type"`
	X      float64    `json:"x"`
	Y      float64    `json:"y"`
	Config FlowConfig `json:"config"`
}

type FlowEdge struct {
	ID   string `json:"id"`
	From string `json:"from"`
	Port string `json:"port"`
	To   string `json:"to"`
}

type Flow struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Enabled bool       `json:"enabled"`
	Nodes   []FlowNode `json:"nodes"`
	Edges   []FlowEdge `json:"edges"`
	Queue   string     `json:"queue,omitempty"`
}

type FlowMeta struct {
	ID      string
	Name    string
	Enabled bool
}

const (
	FlowIssueNoTrigger                      = "no_trigger"
	FlowIssueMultipleTriggers               = "multiple_triggers"
	FlowIssueCycle                          = "cycle"
	FlowIssueUnconnectedNode                = "unconnected_node"
	FlowIssueUnstructuredMerge              = "unstructured_merge"
	FlowIssueUnsupportedNode                = "unsupported_node"
	FlowIssueUnsupportedTrigger             = "unsupported_trigger"
	FlowIssueUnsupportedCondition           = "unsupported_condition"
	FlowIssueUnsupportedAction              = "unsupported_action"
	FlowIssueUnsupportedDisabledControlFlow = "unsupported_disabled_control_flow"
	FlowIssueWaitTooLong                    = "wait_too_long"
	FlowIssueUnmappableToken                = "unmappable_token"
	FlowIssueUserNotResolved                = "user_not_resolved"
	FlowIssueNothingToChange                = "nothing_to_change"
	FlowIssueInvalidTags                    = "invalid_tags"
	FlowIssueUnknownPort                    = "unknown_port"
)

var fgEventTokens = map[string]map[string]string{
	"channel.cheer":                {"bits": "amount", "message": "message"},
	"channel.raid":                 {"viewers": "viewers"},
	"channel.subscribe":            {"tier": "tier"},
	"channel.subscription.message": {"tier": "tier", "months": "months", "streak": "streak", "message": "message"},
	"channel.subscription.gift":    {"tier": "tier", "count": "amount", "total": "total"},
	domain.RewardRedemptionKind:    {"input": "input", "reward": "reward", "cost": "cost"},
	"channel.unban_request.create": {"text": "text"},
	"channel.ad_break.begin":       {"seconds": "seconds"},
	"channel.update":               {"title": "title", "game": "category"},
}

var fgEventOnlyTokens = map[string]bool{
	"bits": true, "viewers": true, "tier": true, "months": true, "input": true,
	"message": true, "streak": true, "total": true, "reward": true, "cost": true,
	"text": true, "seconds": true,
}

func fgIsBareRune(r rune) bool { return r >= 'a' && r <= 'z' }

func fgIsEventRune(r rune) bool { return fgIsBareRune(r) || r == '_' || r == '.' }

func fgBareTokens(text string, repl func(name string) (string, bool)) string {
	return tmpl.MapPlain(text, fgIsBareRune, repl)
}

func fgBuilderTokensToEvent(kind, text string) string {
	tokens := fgEventTokens[kind]
	return fgBareTokens(text, func(name string) (string, bool) {
		mapped, ok := tokens[name]
		return "{event." + mapped + "}", ok
	})
}

func fgEventTokensToBuilder(kind, text string, keepCount bool) string {
	tokens := fgEventTokens[kind]
	keptBuilder := ""
	if keepCount {
		keptBuilder = "count"
	}
	return tmpl.MapPlain(text, fgIsEventRune, func(name string) (string, bool) {
		field, ok := strings.CutPrefix(name, "event.")
		if !ok || strings.Contains(field, ".") {
			return "", false
		}
		for builder, mapped := range tokens {
			if mapped != field || builder == keptBuilder {
				continue
			}
			return "{" + builder + "}", true
		}
		return "", false
	})
}

var fgTriggerPrefixes = []string{"twitch.", "schedule."}

func (n FlowNode) isTrigger() bool {
	if n.Type == "countdown.finished" {
		return true
	}
	for _, prefix := range fgTriggerPrefixes {
		if strings.HasPrefix(n.Type, prefix) {
			return true
		}
	}
	return false
}

func (n FlowNode) isCondition() bool { return strings.HasPrefix(n.Type, "cond.") }

func fgStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func fgNum(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case bool:
		if t {
			return 1
		}
		return 0
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
		if err != nil {
			return 0
		}
		return f
	default:
		return 0
	}
}

func fgAnyToString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

type fgCooldownWindows struct {
	ChannelSeconds float64
	ViewerSeconds  float64
}

func fgCooldownWindowsOf(config FlowConfig) fgCooldownWindows {
	_, hasChannel := config["channelSeconds"]
	_, hasViewer := config["viewerSeconds"]
	if hasChannel || hasViewer {
		return fgCooldownWindows{ChannelSeconds: fgNum(config["channelSeconds"]), ViewerSeconds: fgNum(config["viewerSeconds"])}
	}
	seconds := fgNum(config["seconds"])
	if perUser, _ := config["perUser"].(bool); perUser {
		return fgCooldownWindows{ChannelSeconds: 0, ViewerSeconds: seconds}
	}
	return fgCooldownWindows{ChannelSeconds: seconds, ViewerSeconds: 0}
}

func fgCanNameCooldown(w fgCooldownWindows) bool { return w.ViewerSeconds == 0 && w.ChannelSeconds > 0 }

const (
	fgDefaultRewardOutcome = "leave"
	fgCreatedRewardOutcome = "fulfill"
)

func fgHasRedemptionStep(nodes []FlowNode) bool {
	for _, node := range nodes {
		if node.Type != "reply.redemption" {
			continue
		}
		if disabled, _ := node.Config["disabled"].(bool); !disabled {
			return true
		}
	}
	return false
}

var fgTemplateFields = map[string][]string{
	"reply.shoutout":      {"target"},
	"reply.announce":      {"text"},
	"reply.reply":         {"text"},
	"reply.timeout":       {"target", "reason"},
	"reply.ban":           {"target", "reason"},
	"reply.unban":         {"target"},
	"reply.poll":          {"title", "choices"},
	"reply.prediction":    {"title", "outcomes"},
	"reply.raid":          {"target"},
	"reply.mod":           {"target"},
	"reply.vip":           {"target"},
	"reply.points":        {"target"},
	"reply.points_set":    {"target"},
	"reply.whisper":       {"target", "text"},
	"reply.unban_resolve": {"resolution"},
	"reply.chat":          {"message"},
	"reply.pin":           {"text"},
	"cond.compare":        {"left", "right"},
	"reply.var":           {"value"},
	"reply.text":          {"input", "arg1", "arg2"},
	"reply.math":          {"expression"},
	"reply.loop":          {"times"},
	"reply.http_get":      {"url"},
	"reply.http_post":     {"url", "body"},
	"reply.stream_info":   {"title", "game", "tags"},
	"reply.marker":        {"description"},
	"reply.speak":         {"text"},
	"reply.clip":          {"title", "reply"},
	"cond.cooldown":       {"leftReply", "readyReply"},
}

func fgRecipeName(v any) string { return strings.ToLower(strings.TrimSpace(fgStr(v))) }

func fgVarIdentity(config FlowConfig) map[string]any {
	scope := fgStr(config["scope"])
	if scope == "" {
		scope = "channel"
	}
	return map[string]any{"scope": scope, "name": fgRecipeName(config["name"])}
}

var fgTextOperandOps = map[string][]string{
	"arg1": {"replace", "substring", "split_pick", "contains", "count"},
	"arg2": {"replace", "substring", "split_pick"},
}

func fgTextFieldUsed(field, op string) bool {
	ops, ok := fgTextOperandOps[field]
	if !ok {
		return true
	}
	for _, o := range ops {
		if o == op {
			return true
		}
	}
	return false
}

func fgTextOp(config FlowConfig) string {
	if op := fgStr(config["op"]); op != "" {
		return op
	}
	return "upper"
}

func fgVarConditionOp(config FlowConfig) string {
	if op := fgStr(config["op"]); op != "" {
		return op
	}
	return "eq"
}

var fgVariableActionTypes = map[string]string{
	"set": "var_set", "add": "var_add", "subtract": "var_add", "forget": "var_delete",
}

func fgVariableActionType(config FlowConfig) string {
	if t, ok := fgVariableActionTypes[fgStr(config["do"])]; ok {
		return t
	}
	return "var_set"
}

func fgTargetTemplateFields(node FlowNode, fields []string) []string {
	if !fgStreamTargetNodes[node.Type] {
		return fields
	}
	legacy := fgUsesLegacyTarget(node.Config["who"])
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if _, present := node.Config[field]; !present {
			continue
		}
		if field == "target" && !legacy {
			continue
		}
		out = append(out, field)
	}
	return out
}

func fgTemplateFieldsFor(node FlowNode) []string {
	fields := fgTemplateFields[node.Type]
	switch node.Type {
	case "reply.text":
		op := fgTextOp(node.Config)
		return fgKeepFields(fields, func(field string) bool { return fgTextFieldUsed(field, op) })
	case "reply.var":
		return fgFieldsIf(fgVariableActionType(node.Config) == "var_set", fields)
	case "cond.var":
		return fgFieldsIf(fgVarOpsWithValue[fgVarConditionOp(node.Config)], []string{"value"})
	case "reply.prediction_end":
		return fgFieldsIf(node.Config["status"] == "resolve", []string{"outcome"})
	case "cond.cooldown":
		return fgKeepFields(fields, func(field string) bool { _, present := node.Config[field]; return present })
	default:
		return fgTargetTemplateFields(node, fields)
	}
}

func fgFieldsIf(ok bool, fields []string) []string {
	if ok {
		return fields
	}
	return nil
}

func fgKeepFields(fields []string, keep func(string) bool) []string {
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if keep(field) {
			out = append(out, field)
		}
	}
	return out
}

var fgVarOpsWithValue = map[string]bool{
	"eq": true, "ne": true, "gt": true, "gte": true, "lt": true, "lte": true, "contains": true, "starts": true,
}

var fgRewardEnabledChoices = map[string]*bool{"on": flag(true), "off": flag(false)}

var fgRewardPausedChoices = map[string]bool{"pause": true, "resume": false}

const fgJSONPathSeparator = "."

var fgAPIPortsTable = map[string][2]string{
	"http_get": {"ok", "failure"}, "http_post": {"ok", "failure"}, "points_spend": {"enough", "notEnough"},
}

const (
	fgLoopType   = "reply.loop"
	fgRandomType = "reply.random"
)

var fgLoopPorts = []string{"body", "done"}
var fgCheckPorts = []string{"yes", "no"}

type fgRandomPath struct {
	ID        string
	Path      int
	WeightKey string
}

var fgRandomPaths = func() []fgRandomPath {
	paths := make([]fgRandomPath, domain.MaxRandomBranches)
	for i := range paths {
		paths[i] = fgRandomPath{ID: "p" + strconv.Itoa(i+1), Path: i + 1, WeightKey: "weight" + strconv.Itoa(i+1)}
	}
	return paths
}()

var fgRandomPathCounts = func() []string {
	counts := make([]string, 0, domain.MaxRandomBranches-domain.MinRandomBranches+1)
	for _, p := range fgRandomPaths[domain.MinRandomBranches-1:] {
		counts = append(counts, strconv.Itoa(p.Path))
	}
	return counts
}()

const fgRandomPathDefaultWeight = 1

func fgActiveRandomPaths(config FlowConfig) []fgRandomPath {
	want := fgAnyToString(config["paths"])
	found := fgRandomPathCounts[0]
	for _, c := range fgRandomPathCounts {
		if c == want {
			found = c
			break
		}
	}
	n, _ := strconv.Atoi(found)
	return fgRandomPaths[:n]
}

func fgRandomPathWeight(config FlowConfig, key string) float64 {
	v, ok := config[key]
	if !ok {
		return fgRandomPathDefaultWeight
	}
	return fgNum(v)
}

var fgLightOptionFields = [][2]string{{"brightness", "brightness"}, {"hold_s", "holdS"}}

func fgAwaitingUser(config FlowConfig) bool {
	_, hasUsers := config["users"]
	return !hasUsers && fgStr(config["login"]) == SetupLogin
}

const fgSetupRunText = "[setup-required:run]"

func fgSetupRunPlaceholder() fgAction {
	return fgAction{Type: "chat", Enabled: flag(false), Params: map[string]any{"text": fgSetupRunText}}
}

func fgIsSetupRunPlaceholder(action domain.Action) bool {
	if action.Type != "chat" || action.IsEnabled() {
		return false
	}
	params, err := domain.DecodeParams[domain.TextAction](action.Params)
	return err == nil && params.Text == fgSetupRunText
}

func fgFlowList(value any) []string {
	raw := fgStr(value)
	out := []string{}
	if raw == "" {
		return out
	}
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

type fgViewerEntry struct {
	ID    string
	Login string
}

func fgSplitViewerEntry(s string) (string, string) {
	const sep = ":"
	i := strings.Index(s, sep)
	if i < 0 {
		return s, ""
	}
	rest := s[i+1:]
	if j := strings.Index(rest, sep); j >= 0 {
		rest = rest[:j]
	}
	return s[:i], rest
}

func fgViewerList(config FlowConfig) []fgViewerEntry {
	if fgAwaitingUser(config) {
		return nil
	}
	raw := config["users"]
	if raw == nil {
		raw = fgAnyToString(config["userId"]) + ":" + fgStr(config["login"])
	}
	var out []fgViewerEntry
	for _, entry := range fgFlowList(raw) {
		if entry == ":" {
			continue
		}
		id, login := fgSplitViewerEntry(entry)
		out = append(out, fgViewerEntry{ID: id, Login: login})
	}
	return out
}

var fgTimeLeftParamKeys = [][2]string{
	{"leftCommand", "left_command"}, {"leftReply", "left_reply"}, {"readyReply", "ready_reply"},
}

func fgTimeLeftParams(config FlowConfig) map[string]any {
	out := map[string]any{}
	for _, pair := range fgTimeLeftParamKeys {
		v := strings.TrimSpace(fgStr(config[pair[0]]))
		if v != "" {
			out[pair[1]] = v
		}
	}
	return out
}

func fgTimeLeftConfig(params map[string]any) FlowConfig {
	out := FlowConfig{}
	for _, pair := range fgTimeLeftParamKeys {
		v := fgStr(params[pair[1]])
		if v != "" {
			out[pair[0]] = v
		}
	}
	return out
}

func fgNodePath(id string) string { return "nodes." + id }

type fgEventKindParams struct {
	Kind string `json:"kind"`
}

func fgTriggerKind(trigger domain.Trigger) string {
	if trigger.Type == "reward" {
		return domain.RewardRedemptionKind
	}
	if trigger.Type != "event" {
		return ""
	}
	params, err := domain.DecodeParams[fgEventKindParams](trigger.Params)
	if err != nil {
		return ""
	}
	return params.Kind
}

func fgAmountUnit(trigger domain.Trigger) (string, bool) {
	tokens, ok := fgEventTokens[fgTriggerKind(trigger)]
	if !ok {
		return "", false
	}
	if tokens["bits"] == "amount" {
		return "bits", true
	}
	if tokens["count"] == "amount" {
		return "gifts", true
	}
	return "", false
}

type fgAction struct {
	Type    string
	Enabled *bool
	Params  map[string]any
	Owner   string
}

type fgCondition struct {
	Type   string
	Params map[string]any
	Owner  string
}

type fgBranch struct {
	Weight  float64
	Actions []fgAction
}

type fgBranches struct {
	Owner string
	List  []fgBranch
}

type fgArm struct {
	Key  string
	List []fgAction
}

var fgNestedActionParams = []string{"then", "else", "on_ok", "on_failure", "actions"}

func fgArmsOf(a fgAction) []fgArm {
	var arms []fgArm
	for _, key := range fgNestedActionParams {
		if list, ok := a.Params[key].([]fgAction); ok {
			arms = append(arms, fgArm{Key: key, List: list})
		}
	}
	branches, _ := a.Params["branches"].(fgBranches)
	for i, b := range branches.List {
		arms = append(arms, fgArm{Key: "branches[" + strconv.Itoa(i) + "].actions", List: b.Actions})
	}
	return arms
}

func fgMarshalParams(params map[string]any) codec.RawMessage {
	if len(params) == 0 {
		return nil
	}
	raw, _ := codec.Marshal(params)
	return raw
}

func fgFinalizeCondition(c fgCondition) domain.Condition {
	return domain.Condition{Type: c.Type, Params: fgMarshalParams(c.Params)}
}

func fgFinalizeBranches(b fgBranches) []domain.Branch {
	out := make([]domain.Branch, len(b.List))
	for i, br := range b.List {
		out[i] = domain.Branch{Weight: int(br.Weight), Actions: fgFinalizeActions(br.Actions)}
	}
	return out
}

func fgFinalizeParams(params map[string]any) map[string]any {
	out := make(map[string]any, len(params))
	for k, v := range params {
		switch val := v.(type) {
		case []fgAction:
			out[k] = fgFinalizeActions(val)
		case fgCondition:
			out[k] = fgFinalizeCondition(val)
		case fgBranches:
			out[k] = fgFinalizeBranches(val)
		default:
			out[k] = v
		}
	}
	return out
}

func fgFinalizeAction(a fgAction) domain.Action {
	return domain.Action{Type: a.Type, Enabled: a.Enabled, Params: fgMarshalParams(fgFinalizeParams(a.Params))}
}

func fgFinalizeActions(list []fgAction) []domain.Action {
	out := make([]domain.Action, len(list))
	for i, a := range list {
		out[i] = fgFinalizeAction(a)
	}
	return out
}
