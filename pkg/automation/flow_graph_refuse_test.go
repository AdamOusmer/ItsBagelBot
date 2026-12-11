// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"slices"
	"testing"
)

func fgCommandTriggerNode(id string) FlowNode {
	return fgTestNode(id, "twitch.chat.command", FlowConfig{"trigger": "!hi"})
}

func fgChatActionNode(id, text string) FlowNode {
	return fgTestNode(id, "reply.chat", FlowConfig{"message": text, "reply": "off"})
}

func TestFlowGraphRefusals(t *testing.T) {
	cases := []struct {
		name  string
		flow  Flow
		codes []string
	}{
		{
			name:  "no trigger",
			flow:  fgTestFlow([]FlowNode{fgChatActionNode("a1", "hi")}, nil),
			codes: []string{FlowIssueNoTrigger},
		},
		{
			name: "multiple triggers",
			flow: fgTestFlow([]FlowNode{fgCommandTriggerNode("t1"), fgCommandTriggerNode("t2")}, nil),
			codes: []string{
				FlowIssueMultipleTriggers, FlowIssueMultipleTriggers,
			},
		},
		{
			name: "cycle",
			flow: fgTestFlow(
				[]FlowNode{fgCommandTriggerNode("t1"), fgChatActionNode("a1", "hi"), fgChatActionNode("a2", "bye")},
				[]FlowEdge{fgTestEdge("t1", "next", "a1"), fgTestEdge("a1", "next", "a2"), fgTestEdge("a2", "next", "a1")},
			),
			codes: []string{FlowIssueCycle},
		},
		{
			name: "unconnected node",
			flow: fgTestFlow(
				[]FlowNode{fgCommandTriggerNode("t1"), fgChatActionNode("a1", "hi"), fgChatActionNode("a2", "bye")},
				[]FlowEdge{fgTestEdge("t1", "next", "a1")},
			),
			codes: []string{FlowIssueUnconnectedNode},
		},
		{
			name: "unknown port",
			flow: fgTestFlow(
				[]FlowNode{fgCommandTriggerNode("t1"), fgChatActionNode("a1", "hi")},
				[]FlowEdge{fgTestEdge("t1", "bogus", "a1")},
			),
			codes: []string{FlowIssueUnknownPort},
		},
		{
			name: "user not resolved",
			flow: fgTestFlow(
				[]FlowNode{
					fgCommandTriggerNode("t1"),
					fgTestNode("c1", "cond.user", FlowConfig{"mode": "only", "users": ""}),
					fgChatActionNode("a1", "hi"),
				},
				[]FlowEdge{fgTestEdge("t1", "next", "c1"), fgTestEdge("c1", "yes", "a1")},
			),
			codes: []string{FlowIssueUserNotResolved},
		},
		{
			name: "wait over the delay budget",
			flow: fgTestFlow(
				[]FlowNode{fgCommandTriggerNode("t1"), fgTestNode("w1", "reply.wait", FlowConfig{"seconds": float64(70)})},
				[]FlowEdge{fgTestEdge("t1", "next", "w1")},
			),
			codes: []string{FlowIssueWaitTooLong},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, issues := FlowToDefinition(tc.flow)
			got := fgTestIssueCodes(issues)
			if !slices.Equal(got, tc.codes) {
				t.Fatalf("issues = %v, want codes %v", issues, tc.codes)
			}
		})
	}
}

func TestFlowGraphUnstructuredMerge(t *testing.T) {
	flow := fgTestFlow(
		[]FlowNode{
			fgCommandTriggerNode("t1"),
			fgTestNode("w1", "reply.wait", FlowConfig{"seconds": float64(5)}),
			fgChatActionNode("a2", "a"),
			fgChatActionNode("a3", "j"),
		},
		[]FlowEdge{
			fgTestEdge("t1", "next", "w1"),
			fgTestEdge("t1", "next", "a2"),
			fgTestEdge("w1", "next", "a3"),
			fgTestEdge("a2", "next", "a3"),
		},
	)
	_, issues := FlowToDefinition(flow)
	if !slices.Contains(fgTestIssueCodes(issues), FlowIssueUnstructuredMerge) {
		t.Fatalf("issues = %v, want unstructured_merge", issues)
	}
}
