// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"testing"

	domain "ItsBagelBot/internal/domain/automation"
)

func fgLowerAfterTrigger(t *testing.T, node FlowNode, port string) Definition {
	t.Helper()
	nodes := []FlowNode{fgCommandTriggerNode("t1"), node}
	edges := []FlowEdge{fgTestEdge("t1", "next", node.ID)}
	if port != "" {
		nodes = append(nodes, fgChatActionNode("a1", "hi"))
		edges = append(edges, fgTestEdge(node.ID, port, "a1"))
	}
	def, issues := FlowToDefinition(fgTestFlow(nodes, edges))
	fgAssertNoIssues(t, issues)
	return def
}

func TestFlowGraphPointsChange(t *testing.T) {
	cases := []struct {
		name   string
		config FlowConfig
		want   float64
	}{
		{"explicit take", FlowConfig{"change": "take", "amount": float64(5)}, -5},
		{"explicit add", FlowConfig{"change": "add", "amount": float64(5)}, 5},
		{"no change key, negative amount", FlowConfig{"amount": float64(-5)}, -5},
		{"no change key, positive amount", FlowConfig{"amount": float64(5)}, 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.config["who"] = "self"
			def := fgLowerAfterTrigger(t, fgTestNode("p1", "reply.points", tc.config), "")
			params := fgTestParams[map[string]any](t, def.Actions[0].Params)
			if params["amount"] != tc.want {
				t.Fatalf("amount = %v, want %v", params["amount"], tc.want)
			}
		})
	}
}

func TestFlowGraphCooldownWindows(t *testing.T) {
	cases := []struct {
		name   string
		config FlowConfig
		want   map[string]any
	}{
		{"legacy channel seconds", FlowConfig{"seconds": float64(30), "name": "hug"}, map[string]any{"global_s": float64(30), "name": "hug"}},
		{"legacy per-user seconds", FlowConfig{"seconds": float64(30), "perUser": true, "name": "hug"}, map[string]any{"user_s": float64(30)}},
		{"explicit both", FlowConfig{"channelSeconds": float64(10), "viewerSeconds": float64(5), "name": "hug"}, map[string]any{"global_s": float64(10), "user_s": float64(5)}},
		{"explicit channel only", FlowConfig{"channelSeconds": float64(10), "viewerSeconds": float64(0), "name": "hug"}, map[string]any{"global_s": float64(10), "name": "hug"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def := fgLowerAfterTrigger(t, fgTestNode("c1", "cond.cooldown", tc.config), "yes")
			params := fgTestParams[map[string]any](t, def.Conditions[0].Params)
			if !reflect.DeepEqual(params, tc.want) {
				t.Fatalf("cooldown params = %v, want %v", params, tc.want)
			}
		})
	}
}

func TestFlowGraphIsSetupValue(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"setup reward id", setupRewardID, true},
		{"setup url", setupURL, true},
		{"setup login", SetupLogin, true},
		{"real value", "abc123", false},
		{"non string", float64(5), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsSetupValue(tc.value); got != tc.want {
				t.Fatalf("IsSetupValue(%v) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestFlowGraphPointsOutOfRange(t *testing.T) {
	node := fgTestNode("p1", "reply.points", FlowConfig{"who": "self", "change": "add", "amount": float64(-5)})
	flow := fgTestFlow(
		[]FlowNode{fgCommandTriggerNode("t1"), node},
		[]FlowEdge{fgTestEdge("t1", "next", "p1")},
	)
	_, issues := FlowToDefinition(flow)
	if !fsOnlyIssue(issues, Issue{Path: "nodes.p1.config.amount", Code: domain.CodeOutOfRange}) {
		t.Fatalf("issues = %v, want one out_of_range on nodes.p1.config.amount", issues)
	}
}

func TestFlowGraphLocateIssuesIntoLoopBody(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{
			fgCommandTriggerNode("t1"),
			fgTestNode("l1", "reply.loop", FlowConfig{"times": "3"}),
			fgChatActionNode("body1", "one"),
			fgChatActionNode("body2", "two"),
		},
		[]FlowEdge{
			fgTestEdge("t1", "next", "l1"),
			fgTestEdge("l1", "body", "body1"),
			fgTestEdge("body1", "next", "body2"),
		},
	)
	located := LocateIssues(flow, []Issue{{Path: "actions[0].params.actions[1]", Code: "nothing_to_change"}})
	if len(located) != 1 || located[0].Path != "nodes.body2" {
		t.Fatalf("located = %+v, want nodes.body2", located)
	}
}

func TestFlowGraphLocateIssuesUnknownPathLeftAlone(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{fgCommandTriggerNode("t1"), fgChatActionNode("a1", "hi")},
		[]FlowEdge{fgTestEdge("t1", "next", "a1")},
	)
	issue := Issue{Path: "conditions[9]", Code: "out_of_range"}
	located := LocateIssues(flow, []Issue{issue})
	if len(located) != 1 || located[0] != issue {
		t.Fatalf("located = %+v, want unchanged %+v", located, issue)
	}
}
