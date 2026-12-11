// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"fmt"
	"strconv"

	domain "ItsBagelBot/internal/domain/automation"
)

type fgTail struct {
	From string
	Port string
}

type fgBuilding struct {
	Nodes  []FlowNode
	Edges  []FlowEdge
	Issues []Issue
}

func fgAddNode(b *fgBuilding, nodeType string, config FlowConfig, tails []fgTail) string {
	id := "n" + strconv.Itoa(len(b.Nodes)+1)
	b.Nodes = append(b.Nodes, FlowNode{ID: id, Type: nodeType, Config: config})
	for _, tail := range tails {
		b.Edges = append(b.Edges, FlowEdge{ID: "e" + strconv.Itoa(len(b.Edges)+1), From: tail.From, Port: tail.Port, To: id})
	}
	return id
}

func fgPlacedConfig(action domain.Action, config FlowConfig) FlowConfig {
	if action.Enabled == nil || *action.Enabled {
		return config
	}
	out := FlowConfig{}
	for k, v := range config {
		out[k] = v
	}
	out["disabled"] = true
	return out
}

func fgPlaceGate(b *fgBuilding, condition domain.Condition, path string, tails []fgTail) (string, bool) {
	node, ok := fgConditionToNode(condition)
	if ok {
		return fgAddNode(b, node.Type, node.Config, tails), true
	}
	b.Issues = append(b.Issues, Issue{Path: path, Code: FlowIssueUnsupportedCondition})
	return "", false
}

func fgPlaceIf(b *fgBuilding, action domain.Action, path string, tails []fgTail) []fgTail {
	p, _ := domain.DecodeParams[domain.IfAction](action.Params)
	gate, ok := fgPlaceGate(b, p.Condition, path+".condition", tails)
	if !ok {
		return tails
	}
	yes := fgPlaceActions(b, p.Then, path+".then", []fgTail{{From: gate, Port: "yes"}})
	no := fgPlaceActions(b, p.Else, path+".else", []fgTail{{From: gate, Port: "no"}})
	return append(yes, no...)
}

func fgPlaceParallel(b *fgBuilding, action domain.Action, path string, tails []fgTail) []fgTail {
	p, _ := domain.DecodeParams[domain.ParallelAction](action.Params)
	var out []fgTail
	for i, branch := range p.Branches {
		out = append(out, fgPlaceActions(b, branch.Actions, fmt.Sprintf("%s.params.branches[%d].actions", path, i), tails)...)
	}
	return out
}

func fgPlaceLoop(b *fgBuilding, action domain.Action, path string, tails []fgTail) []fgTail {
	p, _ := domain.DecodeParams[domain.LoopAction](action.Params)
	id := fgAddNode(b, fgLoopType, fgPlacedConfig(action, FlowConfig{"times": p.Times}), tails)
	fgPlaceActions(b, p.Actions, path+".params.actions", []fgTail{{From: id, Port: "body"}})
	return []fgTail{{From: id, Port: "done"}}
}

func fgHTTPGetBranches(action domain.Action) ([]domain.Action, []domain.Action) {
	p, _ := domain.DecodeParams[domain.HTTPGetAction](action.Params)
	return p.OnOK, p.OnFailure
}

func fgHTTPPostBranches(action domain.Action) ([]domain.Action, []domain.Action) {
	p, _ := domain.DecodeParams[domain.HTTPPostAction](action.Params)
	return p.OnOK, p.OnFailure
}

func fgPointsSpendBranches(action domain.Action) ([]domain.Action, []domain.Action) {
	p, _ := domain.DecodeParams[domain.PointsSpendAction](action.Params)
	return p.OnOK, p.OnFailure
}

var fgAPIBranchReaders = map[string]func(domain.Action) ([]domain.Action, []domain.Action){
	"http_get": fgHTTPGetBranches, "http_post": fgHTTPPostBranches, "points_spend": fgPointsSpendBranches,
}

func fgPlaceAPI(b *fgBuilding, action domain.Action, path string, tails []fgTail) []fgTail {
	params, _ := domain.DecodeParams[map[string]any](action.Params)
	node, _ := fgAPIReaders[action.Type](params)
	id := fgAddNode(b, node.Type, fgPlacedConfig(action, node.Config), tails)
	ports := fgAPIPortsTable[action.Type]
	onOK, onFailure := fgAPIBranchReaders[action.Type](action)
	worked := fgPlaceActions(b, onOK, path+".params.on_ok", []fgTail{{From: id, Port: ports[0]}})
	failed := fgPlaceActions(b, onFailure, path+".params.on_failure", []fgTail{{From: id, Port: ports[1]}})
	return append(worked, failed...)
}

func fgPlaceRandom(b *fgBuilding, action domain.Action, path string, tails []fgTail) []fgTail {
	p, _ := domain.DecodeParams[domain.RandomPickAction](action.Params)
	ports := fgRandomPaths[:min(len(p.Branches), len(fgRandomPaths))]
	config := FlowConfig{}
	for i, port := range ports {
		config[port.WeightKey] = float64(p.Branches[i].Weight)
	}
	config["paths"] = strconv.Itoa(len(p.Branches))
	id := fgAddNode(b, fgRandomType, fgPlacedConfig(action, config), tails)
	var out []fgTail
	for i, port := range ports {
		armPath := fmt.Sprintf("%s.params.branches[%d].actions", path, i)
		out = append(out, fgPlaceActions(b, p.Branches[i].Actions, armPath, []fgTail{{From: id, Port: port.ID}})...)
	}
	return out
}

var fgControlReaders map[string]func(*fgBuilding, domain.Action, string, []fgTail) []fgTail

func init() {
	fgControlReaders = map[string]func(*fgBuilding, domain.Action, string, []fgTail) []fgTail{
		"if": fgPlaceIf, "parallel": fgPlaceParallel, "loop": fgPlaceLoop, "random_pick": fgPlaceRandom,
	}
}

func fgDisabledControlFlow(action domain.Action) bool {
	disabled := action.Enabled != nil && !*action.Enabled
	return disabled && (action.Type == "if" || action.Type == "parallel")
}

func fgPlaceAction(b *fgBuilding, action domain.Action, path string, tails []fgTail) []fgTail {
	if fgDisabledControlFlow(action) {
		b.Issues = append(b.Issues, Issue{Path: path, Code: FlowIssueUnsupportedDisabledControlFlow})
		return tails
	}
	if reader, ok := fgControlReaders[action.Type]; ok {
		return reader(b, action, path, tails)
	}
	if _, ok := fgAPIReaders[action.Type]; ok {
		return fgPlaceAPI(b, action, path, tails)
	}
	node, ok := fgActionToNode(action)
	if !ok {
		b.Issues = append(b.Issues, Issue{Path: path, Code: FlowIssueUnsupportedAction})
		return tails
	}
	id := fgAddNode(b, node.Type, fgPlacedConfig(action, node.Config), tails)
	return []fgTail{{From: id, Port: "next"}}
}

func fgPlaceActions(b *fgBuilding, actions []domain.Action, path string, tails []fgTail) []fgTail {
	index := 0
	for index < len(actions) {
		action := actions[index]
		config, end, ok := fgStreamInfoRun(actions, index)
		if ok {
			id := fgAddNode(b, "reply.stream_info", fgPlacedConfig(action, config), tails)
			tails = []fgTail{{From: id, Port: "next"}}
			index = end
			continue
		}
		tails = fgPlaceAction(b, action, fmt.Sprintf("%s[%d]", path, index), tails)
		index++
	}
	return tails
}

func fgPlaceConditions(b *fgBuilding, conditions []domain.Condition, tails []fgTail) []fgTail {
	open := tails
	for i, condition := range conditions {
		gate, ok := fgPlaceGate(b, condition, fmt.Sprintf("conditions[%d]", i), open)
		if ok {
			open = []fgTail{{From: gate, Port: "yes"}}
		}
	}
	return open
}

type fgCounterScan struct {
	Kind     string
	Counters map[string][]string
}

func fgRaiseTemplate(scan fgCounterScan, node FlowNode, field string) string {
	counters := scan.Counters[node.ID]
	return fgEventTokensToBuilder(scan.Kind, fgStr(node.Config[field]), len(counters) > 0)
}

func fgRaiseMessages(b *fgBuilding, kind string) {
	flow := Flow{Nodes: b.Nodes, Edges: b.Edges}
	byID := map[string]FlowNode{}
	for _, n := range b.Nodes {
		byID[n.ID] = n
	}
	scan := fgCounterScan{Kind: kind, Counters: fgPriorCounters(fgCounterGraph{ByID: byID, Outs: fgOutgoing(flow)})}
	for i, node := range b.Nodes {
		updated := FlowConfig{}
		for k, v := range node.Config {
			updated[k] = v
		}
		for _, field := range fgTemplateFieldsFor(node) {
			updated[field] = fgRaiseTemplate(scan, node, field)
		}
		b.Nodes[i].Config = updated
	}
}

func DefinitionToFlow(d Definition, meta FlowMeta) (Flow, []Issue) {
	trigger, ok := fgTriggerToNode(d.Trigger)
	if !ok {
		return Flow{}, []Issue{{Path: "trigger", Code: FlowIssueUnsupportedTrigger}}
	}
	b := &fgBuilding{}
	root := fgAddNode(b, trigger.Type, trigger.Config, nil)
	gated := fgPlaceConditions(b, d.Conditions, []fgTail{{From: root, Port: "next"}})
	fgPlaceActions(b, d.Actions, "actions", gated)
	if len(b.Issues) > 0 {
		return Flow{}, b.Issues
	}
	fgRaiseMessages(b, fgTriggerKind(d.Trigger))
	return Flow{ID: meta.ID, Name: meta.Name, Enabled: meta.Enabled, Queue: d.Queue, Nodes: b.Nodes, Edges: b.Edges}, nil
}
