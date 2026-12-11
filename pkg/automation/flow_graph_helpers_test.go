// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"testing"

	"ItsBagelBot/pkg/codec"
)

func fgTestNode(id, nodeType string, config FlowConfig) FlowNode {
	if config == nil {
		config = FlowConfig{}
	}
	return FlowNode{ID: id, Type: nodeType, Config: config}
}

func fgTestEdge(from, port, to string) FlowEdge {
	return FlowEdge{ID: from + "-" + port + "-" + to, From: from, Port: port, To: to}
}

func fgTestFlow(nodes []FlowNode, edges []FlowEdge) Flow {
	return Flow{ID: "f", Name: "flow", Enabled: true, Nodes: nodes, Edges: edges}
}

func fgTestParams[T any](t *testing.T, raw codec.RawMessage) T {
	t.Helper()
	var v T
	if len(raw) == 0 {
		return v
	}
	if err := codec.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode params: %v", err)
	}
	return v
}

func fgTestIssueCodes(issues []Issue) []string {
	out := make([]string, len(issues))
	for i, issue := range issues {
		out[i] = issue.Code
	}
	return out
}
