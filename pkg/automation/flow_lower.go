// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
)

type fgLowering struct {
	Trigger  domain.Trigger
	ByID     map[string]FlowNode
	Outs     map[string][]FlowEdge
	Counters map[string][]string
	Visited  map[string]bool
	Issues   []Issue
}

type fgDefinition struct {
	Trigger    domain.Trigger
	Conditions []fgCondition
	Actions    []fgAction
	Queue      string
}

func fgTargets(ctx *fgLowering, id, port string) []string {
	var out []string
	for _, e := range ctx.Outs[id] {
		if e.Port == port {
			out = append(out, e.To)
		}
	}
	return out
}

func fgLowerCountToken(ctx *fgLowering, counters []string) (string, bool) {
	eventCount := fgEventTokens[fgTriggerKind(ctx.Trigger)]["count"]
	if eventCount != "" {
		if len(counters) > 0 {
			return "", false
		}
		return "{event." + eventCount + "}", true
	}
	if len(counters) > 1 {
		return "", false
	}
	if len(counters) == 1 {
		return "{counter:" + counters[0] + "}", true
	}
	if ctx.Trigger.Type == domain.TriggerCommand {
		return "{count}", true
	}
	return "", false
}

func fgLowerToken(ctx *fgLowering, name string, counters []string) (string, bool) {
	if name == "count" {
		return fgLowerCountToken(ctx, counters)
	}
	if field := fgEventTokens[fgTriggerKind(ctx.Trigger)][name]; field != "" {
		return "{event." + field + "}", true
	}
	if fgEventOnlyTokens[name] {
		return "", false
	}
	return "{" + name + "}", true
}

func fgLowerTemplate(ctx *fgLowering, node FlowNode, field string) string {
	counters := ctx.Counters[node.ID]
	return fgBareTokens(fgStr(node.Config[field]), func(name string) (string, bool) {
		if lowered, ok := fgLowerToken(ctx, name, counters); ok {
			return lowered, true
		}
		ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID) + "." + field + "." + name, Code: FlowIssueUnmappableToken})
		return "{" + name + "}", true
	})
}

func fgLoweredConfig(ctx *fgLowering, node FlowNode) FlowConfig {
	lowered := FlowConfig{}
	for k, v := range node.Config {
		lowered[k] = v
	}
	for _, field := range fgTemplateFieldsFor(node) {
		lowered[field] = fgLowerTemplate(ctx, node, field)
	}
	return lowered
}

func fgEarliest(ctx *fgLowering, shared []string) []string {
	later := map[string]bool{}
	for _, id := range shared {
		for _, e := range ctx.Outs[id] {
			later[e.To] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(shared), func(id string) bool { return later[id] })
}

func fgInAll(sets []fgReachSet, id string) bool {
	return !slices.ContainsFunc(sets, func(s fgReachSet) bool { return !s.Has[id] })
}

func fgSharedByAll(ctx *fgLowering, sets []fgReachSet) []string {
	var candidates []string
	for _, id := range sets[0].Order {
		if fgInAll(sets, id) {
			candidates = append(candidates, id)
		}
	}
	return fgEarliest(ctx, candidates)
}

func fgCommonJoins(ctx *fgLowering, entries []string) []string {
	unique := map[string]bool{}
	for _, e := range entries {
		unique[e] = true
	}
	if len(unique) < 2 {
		return nil
	}
	sets := make([]fgReachSet, len(entries))
	for i, e := range entries {
		sets[i] = fgReachable(ctx.Outs, e)
	}
	return fgSharedByAll(ctx, sets)
}

func fgOrderedUnion(ctx *fgLowering, ids []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range ids {
		for _, r := range fgReachable(ctx.Outs, id).Order {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	return out
}

func fgEveryReaches(ctx *fgLowering, ids []string, joins []string) bool {
	for _, id := range ids {
		reach := fgReachable(ctx.Outs, id)
		if !slices.ContainsFunc(joins, func(j string) bool { return reach.Has[j] }) {
			return false
		}
	}
	return true
}

func fgReachUnion(ctx *fgLowering, ids []string) map[string]bool {
	union := map[string]bool{}
	for _, id := range ids {
		for _, r := range fgReachable(ctx.Outs, id).Order {
			union[r] = true
		}
	}
	return union
}

func fgArmJoins(ctx *fgLowering, first, second []string) []string {
	if len(first) == 0 || len(second) == 0 {
		return nil
	}
	other := fgReachUnion(ctx, second)
	candidates := slices.DeleteFunc(fgOrderedUnion(ctx, first), func(id string) bool { return !other[id] })
	joins := fgEarliest(ctx, candidates)
	all := append(append([]string{}, first...), second...)
	if fgEveryReaches(ctx, all, joins) {
		return joins
	}
	return nil
}

type fgStops []string

func (s fgStops) has(id string) bool { return slices.Contains(s, id) }

func fgExtended(stop fgStops, joins []string) fgStops {
	out := slices.Clone(stop)
	for _, j := range joins {
		if !out.has(j) {
			out = append(out, j)
		}
	}
	return out
}

func fgVisit(ctx *fgLowering, id string) bool {
	if !ctx.Visited[id] {
		ctx.Visited[id] = true
		return true
	}
	ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(id), Code: FlowIssueUnstructuredMerge})
	return false
}

func fgUserListResolved(config FlowConfig) bool {
	if fgAwaitingUser(config) {
		return true
	}
	viewers := fgViewerList(config)
	if len(viewers) == 0 {
		return false
	}
	for _, v := range viewers {
		if v.ID == "" {
			return false
		}
	}
	return true
}

func fgWriteCondition(ctx *fgLowering, node FlowNode) fgCondition {
	write, ok := fgConditionWriters[node.Type]
	if !ok {
		ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID), Code: FlowIssueUnsupportedNode})
		return fgCondition{Type: node.Type}
	}
	if node.Type == "cond.user" && !fgUserListResolved(node.Config) {
		ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID), Code: FlowIssueUserNotResolved})
		return fgCondition{Type: "users"}
	}
	cond := write(fgLoweredConfig(ctx, node))
	cond.Owner = node.ID
	return cond
}

func fgRangeIssue(ctx *fgLowering, node FlowNode, field string) {
	ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID) + ".config." + field, Code: domain.CodeOutOfRange})
}

func fgPerBelowMinimum(config FlowConfig) bool {
	return strings.TrimSpace(fgAnyToString(config["per"])) != "" && fgNum(config["per"]) < 1
}

func fgTruthyAny(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case float64:
		return t != 0
	default:
		return true
	}
}

func fgActionConfig(ctx *fgLowering, node FlowNode) FlowConfig {
	config := fgLoweredConfig(ctx, node)
	switch node.Type {
	case "reply.points":
		if fgTruthyAny(config["change"]) && fgNum(config["amount"]) < 0 {
			fgRangeIssue(ctx, node, "amount")
		}
		return config
	case "reply.countdown_add", "reply.cooldown_add":
		if fgPerBelowMinimum(config) {
			fgRangeIssue(ctx, node, "per")
		}
		if _, ok := fgAmountUnit(ctx.Trigger); ok {
			return config
		}
		config["per"] = ""
		return config
	default:
		return config
	}
}

func fgWriteAction(ctx *fgLowering, node FlowNode) []fgAction {
	write, ok := fgActionWriters[node.Type]
	if !ok {
		ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID), Code: FlowIssueUnsupportedNode})
		return []fgAction{{Type: node.Type}}
	}
	actions := write(fgActionConfig(ctx, node))
	if len(actions) == 0 {
		ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID), Code: FlowIssueNothingToChange})
	}
	if node.Type == "reply.stream_info" && fgInvalidLiteralTags(node.Config["tags"]) {
		ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID) + ".tags", Code: FlowIssueInvalidTags})
	}
	out := make([]fgAction, len(actions))
	for i, a := range actions {
		out[i] = fgOwnAction(ctx, node, a)
	}
	return out
}

func fgWithEnabled(node FlowNode, action fgAction) fgAction {
	if disabled, ok := node.Config["disabled"].(bool); ok && disabled {
		action.Enabled = flag(false)
	}
	return action
}

func fgOwnAction(ctx *fgLowering, node FlowNode, action fgAction) fgAction {
	if action.Type == "delay" {
		if ms, ok := action.Params["ms"].(int64); ok && float64(ms) > float64(domain.MaxDelayMS) {
			ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(node.ID), Code: FlowIssueWaitTooLong})
		}
	}
	action.Owner = node.ID
	return fgWithEnabled(node, action)
}

func fgNestedLists(action fgAction) [][]fgAction {
	arms := fgArmsOf(action)
	out := make([][]fgAction, len(arms))
	for i, arm := range arms {
		out[i] = arm.List
	}
	return out
}

func fgWaits(list []fgAction) bool {
	return slices.ContainsFunc(list, fgActionWaits)
}

func fgActionWaits(a fgAction) bool {
	return a.Type == "delay" || slices.ContainsFunc(fgNestedLists(a), fgWaits)
}

func fgForkPauses(paths [][]fgAction) bool {
	if len(paths) <= 1 {
		return false
	}
	for _, p := range paths {
		if fgWaits(p) {
			return true
		}
	}
	return false
}

func fgFork(paths [][]fgAction, source string) []fgAction {
	if len(paths) < 2 {
		if len(paths) == 1 {
			return paths[0]
		}
		return nil
	}
	branches := make([]fgBranch, len(paths))
	for i, p := range paths {
		branches[i] = fgBranch{Weight: 1, Actions: p}
	}
	return []fgAction{{Type: "parallel", Params: map[string]any{"branches": fgBranches{Owner: source, List: branches}}}}
}

func fgLowerRest(ctx *fgLowering, joins []string, stop fgStops) []fgAction {
	open := fgNotStopped(joins, stop)
	if len(open) == 0 {
		return nil
	}
	return fgLowerEntries(ctx, open, stop, "")
}

func fgNotStopped(ids []string, stop fgStops) []string {
	var open []string
	for _, id := range ids {
		if !stop.has(id) {
			open = append(open, id)
		}
	}
	return open
}

func fgLowerPaths(ctx *fgLowering, ids []string, bound fgStops) [][]fgAction {
	var paths [][]fgAction
	for _, id := range ids {
		if p := fgLowerFrom(ctx, id, bound); len(p) > 0 {
			paths = append(paths, p)
		}
	}
	return paths
}

func fgMergeAnchor(joins []string, stop fgStops) string {
	if len(joins) > 0 {
		return joins[0]
	}
	if len(stop) > 0 {
		return stop[0]
	}
	return ""
}

func fgLowerEntries(ctx *fgLowering, entries []string, stop fgStops, source string) []fgAction {
	filtered := fgNotStopped(entries, stop)
	if len(filtered) == 1 {
		return fgLowerFrom(ctx, filtered[0], stop)
	}
	joins := fgCommonJoins(ctx, filtered)
	paths := fgLowerPaths(ctx, filtered, fgExtended(stop, joins))
	if anchor := fgMergeAnchor(joins, stop); anchor != "" && fgForkPauses(paths) {
		ctx.Issues = append(ctx.Issues, Issue{Path: fgNodePath(anchor), Code: FlowIssueUnstructuredMerge})
	}
	return append(fgFork(paths, source), fgLowerRest(ctx, joins, stop)...)
}

func fgLowerFrom(ctx *fgLowering, id string, stop fgStops) []fgAction {
	var actions []fgAction
	entries := []string{id}
	source := id
	for len(entries) == 1 {
		current := entries[0]
		if stop.has(current) || !fgVisit(ctx, current) {
			return actions
		}
		node := ctx.ByID[current]
		if control, ok := fgControlActions(ctx, node, stop); ok {
			return append(actions, control...)
		}
		actions = append(actions, fgWriteAction(ctx, node)...)
		source = current
		entries = fgTargets(ctx, current, "next")
	}
	return append(actions, fgLowerEntries(ctx, entries, stop, source)...)
}

func fgControlActions(ctx *fgLowering, node FlowNode, stop fgStops) ([]fgAction, bool) {
	if node.isCondition() {
		return fgLowerBranch(ctx, node, stop), true
	}
	switch node.Type {
	case fgLoopType:
		return fgLowerLoop(ctx, node, stop), true
	case fgRandomType:
		return fgLowerRandom(ctx, node, stop), true
	}
	if _, ok := fgAPIWriters[node.Type]; ok {
		return fgLowerAPI(ctx, node, stop), true
	}
	return nil, false
}

type fgArms struct {
	First  []fgAction
	Second []fgAction
	Rest   []fgAction
}

func fgLowerArms(ctx *fgLowering, node FlowNode, ports [2]string, stop fgStops) fgArms {
	first := fgTargets(ctx, node.ID, ports[0])
	second := fgTargets(ctx, node.ID, ports[1])
	joins := fgArmJoins(ctx, first, second)
	bound := fgExtended(stop, joins)
	return fgArms{
		First:  fgLowerEntries(ctx, first, bound, node.ID),
		Second: fgLowerEntries(ctx, second, bound, node.ID),
		Rest:   fgLowerRest(ctx, joins, stop),
	}
}

func fgLowerBranch(ctx *fgLowering, node FlowNode, stop fgStops) []fgAction {
	cond := fgWriteCondition(ctx, node)
	arms := fgLowerArms(ctx, node, [2]string{fgCheckPorts[0], fgCheckPorts[1]}, stop)
	params := map[string]any{"condition": cond}
	if len(arms.First) > 0 {
		params["then"] = arms.First
	}
	if len(arms.Second) > 0 {
		params["else"] = arms.Second
	}
	action := fgAction{Type: "if", Params: params, Owner: node.ID}
	return append([]fgAction{action}, arms.Rest...)
}

func fgRandomJoins(ctx *fgLowering, paths [][]string) []string {
	if slices.ContainsFunc(paths, func(p []string) bool { return len(p) == 0 }) {
		return nil
	}
	flat := slices.Concat(paths...)
	reached := make([]fgReachSet, len(flat))
	for i, id := range flat {
		reached[i] = fgReachable(ctx.Outs, id)
	}
	return fgSharedByAll(ctx, reached)
}

func fgLowerRandom(ctx *fgLowering, node FlowNode, stop fgStops) []fgAction {
	ports := fgActiveRandomPaths(node.Config)
	paths := make([][]string, len(ports))
	for i, p := range ports {
		paths[i] = fgTargets(ctx, node.ID, p.ID)
	}
	joins := fgRandomJoins(ctx, paths)
	bound := fgExtended(stop, joins)
	branches := make([]fgBranch, len(ports))
	for i, p := range ports {
		branches[i] = fgBranch{Weight: fgRandomPathWeight(node.Config, p.WeightKey), Actions: fgLowerEntries(ctx, paths[i], bound, node.ID)}
	}
	action := fgWithEnabled(node, fgAction{Type: "random_pick", Params: map[string]any{"branches": fgBranches{List: branches}}, Owner: node.ID})
	return append([]fgAction{action}, fgLowerRest(ctx, joins, stop)...)
}

func fgLowerLoop(ctx *fgLowering, node FlowNode, stop fgStops) []fgAction {
	times := fgStr(fgLoweredConfig(ctx, node)["times"])
	arms := fgLowerArms(ctx, node, [2]string{fgLoopPorts[0], fgLoopPorts[1]}, stop)
	params := map[string]any{"times": times}
	if len(arms.First) > 0 {
		params["actions"] = arms.First
	}
	action := fgWithEnabled(node, fgAction{Type: "loop", Params: params, Owner: node.ID})
	return append(append([]fgAction{action}, arms.Second...), arms.Rest...)
}

func fgLowerAPI(ctx *fgLowering, node FlowNode, stop fgStops) []fgAction {
	action := fgAPIWriters[node.Type](fgLoweredConfig(ctx, node))
	ports := fgAPIPortsTable[action.Type]
	arms := fgLowerArms(ctx, node, ports, stop)
	params := map[string]any{}
	for k, v := range action.Params {
		params[k] = v
	}
	if len(arms.First) > 0 {
		params["on_ok"] = arms.First
	}
	if len(arms.Second) > 0 {
		params["on_failure"] = arms.Second
	}
	action.Params = params
	out := fgWithEnabled(node, action)
	out.Owner = node.ID
	return append([]fgAction{out}, arms.Rest...)
}

func fgLeadingGate(ctx *fgLowering, entries []string) (FlowNode, bool) {
	if len(entries) != 1 {
		return FlowNode{}, false
	}
	node := ctx.ByID[entries[0]]
	if node.isCondition() && len(fgTargets(ctx, node.ID, "no")) == 0 {
		return node, true
	}
	return FlowNode{}, false
}

func fgLowerRoot(ctx *fgLowering, trigger FlowNode) ([]fgCondition, []fgAction) {
	var conditions []fgCondition
	source := trigger.ID
	entries := fgTargets(ctx, trigger.ID, "next")
	for {
		gate, ok := fgLeadingGate(ctx, entries)
		if !ok {
			break
		}
		fgVisit(ctx, gate.ID)
		conditions = append(conditions, fgWriteCondition(ctx, gate))
		source = gate.ID
		entries = fgTargets(ctx, gate.ID, "yes")
	}
	return conditions, fgLowerEntries(ctx, entries, nil, source)
}

func fgAssembled(f Flow, trigger domain.Trigger, conditions []fgCondition, actions []fgAction) fgDefinition {
	def := fgDefinition{Trigger: trigger}
	if queue := fgRecipeName(f.Queue); queue != "" {
		def.Queue = queue
	}
	if len(conditions) > 0 {
		def.Conditions = conditions
	}
	if len(actions) > 0 {
		def.Actions = actions
	}
	return def
}

func fgTriggerConfig(f Flow, trigger FlowNode) FlowConfig {
	if trigger.Type != "twitch.reward" || !fgHasRedemptionStep(f.Nodes) {
		return trigger.Config
	}
	merged := FlowConfig{}
	for k, v := range trigger.Config {
		merged[k] = v
	}
	merged["onRedeem"] = "leave"
	return merged
}

func fgLowerFlow(f Flow) (fgDefinition, []Issue) {
	trigger, triggerIssues := fgTriggerNodeOf(f)
	if len(triggerIssues) > 0 {
		return fgDefinition{}, triggerIssues
	}
	written, ok := fgWriteTrigger(trigger.Type, fgTriggerConfig(f, trigger))
	byID := map[string]FlowNode{}
	for _, n := range f.Nodes {
		byID[n.ID] = n
	}
	ctx := &fgLowering{
		Trigger: written, ByID: byID, Outs: fgOutgoing(f), Counters: map[string][]string{},
		Visited: map[string]bool{trigger.ID: true},
	}
	counterCtx := fgCounterGraph{Outs: ctx.Outs, ByID: byID}
	if shape := fgShapeIssues(f, trigger, counterCtx); len(shape) > 0 {
		return fgDefinition{}, shape
	}
	if !ok {
		return fgDefinition{}, []Issue{{Path: fgNodePath(trigger.ID), Code: FlowIssueUnsupportedNode}}
	}
	ctx.Counters = fgPriorCounters(counterCtx)
	conditions, actions := fgLowerRoot(ctx, trigger)
	if len(ctx.Issues) > 0 {
		return fgDefinition{}, ctx.Issues
	}
	return fgAssembled(f, written, conditions, actions), nil
}

func fgFinalizeDefinition(def fgDefinition) Definition {
	out := Definition{Version: domain.Version, Trigger: def.Trigger, Queue: def.Queue}
	if len(def.Conditions) > 0 {
		out.Conditions = make([]domain.Condition, len(def.Conditions))
		for i, c := range def.Conditions {
			out.Conditions[i] = fgFinalizeCondition(c)
		}
	}
	if len(def.Actions) > 0 {
		out.Actions = fgFinalizeActions(def.Actions)
	}
	return out
}

func FlowToDefinition(f Flow) (Definition, []Issue) {
	def, issues := fgLowerFlow(f)
	if len(issues) > 0 {
		return Definition{}, issues
	}
	return fgFinalizeDefinition(def), nil
}
