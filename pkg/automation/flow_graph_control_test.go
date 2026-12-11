// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
)

func fgAssertNoIssues(t *testing.T, issues []Issue) {
	t.Helper()
	if len(issues) > 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
}

func fgRequireActionTypes(t *testing.T, actions []domain.Action, want ...string) {
	t.Helper()
	got := make([]string, len(actions))
	for i, a := range actions {
		got[i] = a.Type
	}
	if !slices.Equal(got, want) {
		t.Fatalf("action types = %v, want %v", got, want)
	}
}

func fgRoundTrip(t *testing.T, def Definition) Definition {
	t.Helper()
	back, issues := DefinitionToFlow(def, FlowMeta{ID: "f", Name: "flow", Enabled: true})
	fgAssertNoIssues(t, issues)
	redef, issues := FlowToDefinition(back)
	fgAssertNoIssues(t, issues)
	return redef
}

func fgNodeDisabled(n FlowNode) bool {
	disabled, ok := n.Config["disabled"].(bool)
	return ok && disabled
}

func TestFlowGraphIfBranchRoundTrip(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{
			fgCommandTriggerNode("t1"),
			fgTestNode("c1", "cond.compare", FlowConfig{"left": "amount", "op": "gte", "right": "1"}),
			fgChatActionNode("yes", "yes-branch"),
			fgChatActionNode("no", "no-branch"),
		},
		[]FlowEdge{
			fgTestEdge("t1", "next", "c1"),
			fgTestEdge("c1", "yes", "yes"),
			fgTestEdge("c1", "no", "no"),
		},
	)

	def, issues := FlowToDefinition(flow)
	fgAssertNoIssues(t, issues)
	fgRequireActionTypes(t, def.Actions, "if")
	p := fgTestParams[struct {
		Then []domain.Action `json:"then"`
		Else []domain.Action `json:"else"`
	}](t, def.Actions[0].Params)
	fgRequireActionTypes(t, p.Then, "chat")
	fgRequireActionTypes(t, p.Else, "chat")
	fgRequireActionTypes(t, fgRoundTrip(t, def).Actions, "if")
}

func TestFlowGraphLoopRoundTrip(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{
			fgCommandTriggerNode("t1"),
			fgTestNode("l1", "reply.loop", FlowConfig{"times": "3"}),
			fgChatActionNode("body", "in-loop"),
			fgChatActionNode("after", "after-loop"),
		},
		[]FlowEdge{
			fgTestEdge("t1", "next", "l1"),
			fgTestEdge("l1", "body", "body"),
			fgTestEdge("l1", "done", "after"),
		},
	)

	def, issues := FlowToDefinition(flow)
	fgAssertNoIssues(t, issues)
	fgRequireActionTypes(t, def.Actions, "loop", "chat")
	p := fgTestParams[domain.LoopAction](t, def.Actions[0].Params)
	if p.Times != "3" {
		t.Fatalf("loop params = %+v", p)
	}
	fgRequireActionTypes(t, p.Actions, "chat")
}

func TestFlowGraphRandomPickRoundTrip(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{
			fgCommandTriggerNode("t1"),
			fgTestNode("r1", "reply.random", FlowConfig{"paths": "2"}),
			fgChatActionNode("p1", "path-one"),
			fgChatActionNode("p2", "path-two"),
		},
		[]FlowEdge{
			fgTestEdge("t1", "next", "r1"),
			fgTestEdge("r1", "p1", "p1"),
			fgTestEdge("r1", "p2", "p2"),
		},
	)

	def, issues := FlowToDefinition(flow)
	fgAssertNoIssues(t, issues)
	fgRequireActionTypes(t, def.Actions, "random_pick")
	p := fgTestParams[domain.RandomPickAction](t, def.Actions[0].Params)
	if len(p.Branches) != 2 {
		t.Fatalf("branches = %+v", p.Branches)
	}

	rp := fgTestParams[domain.RandomPickAction](t, fgRoundTrip(t, def).Actions[0].Params)
	if len(rp.Branches) != 2 {
		t.Fatalf("round trip branches = %+v", rp.Branches)
	}
}

func TestFlowGraphAPIBranchesAndFork(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{
			fgCommandTriggerNode("t1"),
			fgTestNode("h1", "reply.http_get", FlowConfig{"url": "https://example.com"}),
			fgChatActionNode("ok", "worked"),
			fgChatActionNode("fail", "failed"),
		},
		[]FlowEdge{
			fgTestEdge("t1", "next", "h1"),
			fgTestEdge("h1", "ok", "ok"),
			fgTestEdge("h1", "failure", "fail"),
		},
	)

	def, issues := FlowToDefinition(flow)
	fgAssertNoIssues(t, issues)
	fgRequireActionTypes(t, def.Actions, "http_get")
	p := fgTestParams[domain.HTTPGetAction](t, def.Actions[0].Params)
	if p.URL != "https://example.com" {
		t.Fatalf("http_get params = %+v", p)
	}
	if len(p.OnOK) != 1 || len(p.OnFailure) != 1 {
		t.Fatalf("http_get params = %+v", p)
	}
}

func TestFlowGraphForkSavesAsParallel(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{
			fgCommandTriggerNode("t1"),
			fgChatActionNode("a2", "branch-a"),
			fgChatActionNode("a3", "branch-b"),
		},
		[]FlowEdge{fgTestEdge("t1", "next", "a2"), fgTestEdge("t1", "next", "a3")},
	)

	def, issues := FlowToDefinition(flow)
	fgAssertNoIssues(t, issues)
	fgRequireActionTypes(t, def.Actions, "parallel")
	p := fgTestParams[domain.ParallelAction](t, def.Actions[0].Params)
	if len(p.Branches) != 2 {
		t.Fatalf("branches = %+v", p.Branches)
	}
	fgRequireActionTypes(t, fgRoundTrip(t, def).Actions, "parallel")
}

func TestFlowGraphDisabledActionStaysDisabled(t *testing.T) {
	node := fgChatActionNode("a1", "hi")
	node.Config["disabled"] = true
	flow := fgTestFlow(
		[]FlowNode{fgCommandTriggerNode("t1"), node},
		[]FlowEdge{fgTestEdge("t1", "next", "a1")},
	)
	def, issues := FlowToDefinition(flow)
	fgAssertNoIssues(t, issues)
	if len(def.Actions) != 1 || def.Actions[0].IsEnabled() {
		t.Fatalf("actions = %v, want one disabled action", def.Actions)
	}

	back, issues := DefinitionToFlow(def, FlowMeta{ID: "f", Name: "flow", Enabled: true})
	fgAssertNoIssues(t, issues)
	if !slices.ContainsFunc(back.Nodes, fgNodeDisabled) {
		t.Fatalf("nodes = %+v, want a disabled node", back.Nodes)
	}
}
