// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import "slices"

func fgOutgoing(f Flow) map[string][]FlowEdge {
	outs := map[string][]FlowEdge{}
	for _, edge := range f.Edges {
		outs[edge.From] = append(outs[edge.From], edge)
	}
	return outs
}

type fgCounterGraph struct {
	Outs map[string][]FlowEdge
	ByID map[string]FlowNode
}

func fgDedupLimit2(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
		if len(out) == 2 {
			break
		}
	}
	return out
}

func fgPropagateCounters(prior map[string][]string, counts map[string]int, pending []string, id string, names []string) []string {
	merged := fgDedupLimit2(append(append([]string{}, prior[id]...), names...))
	prior[id] = merged
	counts[id]--
	if counts[id] == 0 {
		pending = append(pending, id)
	}
	return pending
}

func fgInDegrees(outs map[string][]FlowEdge) map[string]int {
	counts := map[string]int{}
	for _, edges := range outs {
		for _, e := range edges {
			counts[e.To]++
		}
	}
	return counts
}

func fgSourceIDs(byID map[string]FlowNode, counts map[string]int) []string {
	var ids []string
	for id := range byID {
		if counts[id] == 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func fgPriorCounters(ctx fgCounterGraph) map[string][]string {
	counts := fgInDegrees(ctx.Outs)
	pending := fgSourceIDs(ctx.ByID, counts)
	prior := map[string][]string{}
	for i := 0; i < len(pending); i++ {
		id := pending[i]
		after := fgCountersAfter(ctx.ByID[id], prior[id])
		for _, edge := range ctx.Outs[id] {
			pending = fgPropagateCounters(prior, counts, pending, edge.To, after)
		}
	}
	return prior
}

func fgCountersAfter(node FlowNode, before []string) []string {
	if node.Type != "reply.counter" {
		return before
	}
	return fgDedupLimit2(append(append([]string{}, before...), fgStr(node.Config["counter"])))
}

func fgFindCycleNode(outs map[string][]FlowEdge, start string) string {
	done := map[string]bool{}
	onPath := map[string]bool{}
	var walk func(id string) string
	walk = func(id string) string {
		if onPath[id] {
			return id
		}
		if done[id] {
			return ""
		}
		onPath[id] = true
		for _, edge := range outs[id] {
			if hit := walk(edge.To); hit != "" {
				return hit
			}
		}
		delete(onPath, id)
		done[id] = true
		return ""
	}
	return walk(start)
}

type fgReachSet struct {
	Order []string
	Has   map[string]bool
}

func fgReachable(outs map[string][]FlowEdge, id string) fgReachSet {
	seen := map[string]bool{id: true}
	order := []string{id}
	for i := 0; i < len(order); i++ {
		order = fgAppendUnseen(order, seen, outs[order[i]])
	}
	return fgReachSet{Order: order, Has: seen}
}

func fgAppendUnseen(order []string, seen map[string]bool, edges []FlowEdge) []string {
	for _, edge := range edges {
		if !seen[edge.To] {
			seen[edge.To] = true
			order = append(order, edge.To)
		}
	}
	return order
}

func fgTriggerNodeOf(f Flow) (FlowNode, []Issue) {
	triggers := slices.DeleteFunc(slices.Clone(f.Nodes), func(n FlowNode) bool { return !n.isTrigger() })
	switch len(triggers) {
	case 0:
		return FlowNode{}, []Issue{{Path: "nodes", Code: FlowIssueNoTrigger}}
	case 1:
		return triggers[0], nil
	}
	ids := make([]string, len(triggers))
	for i, n := range triggers {
		ids[i] = n.ID
	}
	return FlowNode{}, fgIssuesAt(ids, FlowIssueMultipleTriggers)
}

func fgIssuesAt(ids []string, code string) []Issue {
	issues := make([]Issue, len(ids))
	for i, id := range ids {
		issues[i] = Issue{Path: fgNodePath(id), Code: code}
	}
	return issues
}

func fgUnknownPortIssues(f Flow, byID map[string]FlowNode) []Issue {
	var ids []string
	for _, edge := range f.Edges {
		if source, bad := fgUnknownPortSource(byID, edge); bad && !slices.Contains(ids, source.ID) {
			ids = append(ids, source.ID)
		}
	}
	return fgIssuesAt(ids, FlowIssueUnknownPort)
}

func fgUnknownPortSource(byID map[string]FlowNode, edge FlowEdge) (FlowNode, bool) {
	source, ok := byID[edge.From]
	return source, ok && !slices.Contains(fgOutputPorts(source), edge.Port)
}

func fgDanglingEnd(e FlowEdge, known map[string]bool) (string, bool) {
	if known[e.From] {
		return e.To, !known[e.To]
	}
	return e.From, true
}

func fgDetachedIDs(f Flow, attached fgReachSet) []string {
	var ids []string
	for _, n := range f.Nodes {
		if !attached.Has[n.ID] {
			ids = append(ids, n.ID)
		}
	}
	return ids
}

func fgUnconnectedIDs(f Flow, attached fgReachSet) []string {
	known := map[string]bool{}
	for _, n := range f.Nodes {
		known[n.ID] = true
	}
	ids := fgDetachedIDs(f, attached)
	for _, e := range f.Edges {
		if id, dangling := fgDanglingEnd(e, known); dangling {
			ids = append(ids, id)
		}
	}
	return ids
}

func fgShapeIssues(f Flow, trigger FlowNode, ctx fgCounterGraph) []Issue {
	if ports := fgUnknownPortIssues(f, ctx.ByID); len(ports) > 0 {
		return ports
	}
	if cycle := fgFindCycleNode(ctx.Outs, trigger.ID); cycle != "" {
		return []Issue{{Path: fgNodePath(cycle), Code: FlowIssueCycle}}
	}
	return fgIssuesAt(fgUnconnectedIDs(f, fgReachable(ctx.Outs, trigger.ID)), FlowIssueUnconnectedNode)
}
