// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"testing"

	"ItsBagelBot/pkg/codec"
)

func flTestNode(id, nodeType string) FlowNode {
	return FlowNode{ID: id, Type: nodeType, X: 0, Y: 0, Config: FlowConfig{}}
}

func flTestFlow(nodes []FlowNode, edges []FlowEdge) Flow {
	return Flow{ID: "x", Name: "x", Enabled: true, Nodes: nodes, Edges: edges}
}

func flHugFlow() Flow {
	return flTestFlow(
		[]FlowNode{flTestNode("a", "twitch.chat.command"), flTestNode("b", "cond.chance"), flTestNode("c", "reply.chat"), flTestNode("d", "reply.chat")},
		[]FlowEdge{
			{ID: "1", From: "a", Port: "next", To: "b"},
			{ID: "2", From: "b", Port: "yes", To: "c"},
			{ID: "3", From: "b", Port: "no", To: "d"},
		},
	)
}

func TestPreviewFlowBoxesCarryKindStartAtOriginAndReadLeftToRight(t *testing.T) {
	preview := PreviewFlow(flHugFlow())
	kinds := make([]int, len(preview.N))
	minX, minY := preview.N[0][0], preview.N[0][1]
	for i, box := range preview.N {
		kinds[i] = box[3]
		minX = min(minX, box[0])
		minY = min(minY, box[1])
	}
	if !reflect.DeepEqual(kinds, []int{0, 1, 2, 2}) {
		t.Fatalf("kinds got %v", kinds)
	}
	if minX != 0 || minY != 0 {
		t.Fatalf("origin got (%d,%d)", minX, minY)
	}
	if preview.N[1][0] <= preview.N[0][0] {
		t.Fatalf("second box not right of first: %v vs %v", preview.N[1], preview.N[0])
	}
}

func TestPreviewFlowWiresPointAtBoxIndexesAndMarkTheSecondBranch(t *testing.T) {
	want := [][3]int{{0, 1, 0}, {1, 2, 0}, {1, 3, 1}}
	if got := PreviewFlow(flHugFlow()).E; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestPreviewFlowStaysSmallEnoughToStoreOnTheRow(t *testing.T) {
	raw, err := codec.Marshal(PreviewFlow(flHugFlow()))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) >= 120 {
		t.Fatalf("len %d >= 120", len(raw))
	}
}

func TestPreviewFlowDropsAWireToAMissingStep(t *testing.T) {
	broken := flTestFlow([]FlowNode{flTestNode("a", "twitch.follow")}, []FlowEdge{{ID: "1", From: "a", Port: "next", To: "gone"}})
	if got := PreviewFlow(broken).E; len(got) != 0 {
		t.Fatalf("got %v want none", got)
	}
}

func TestPreviewFlowEmptyFlowPreviewsAsNothing(t *testing.T) {
	got := PreviewFlow(flTestFlow(nil, nil))
	want := FlowPreview{N: [][4]int{}, E: [][3]int{}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestPreviewFlowLinesUpALoneNextStep(t *testing.T) {
	flow := flTestFlow(
		[]FlowNode{flTestNode("a", "twitch.follow"), flTestNode("b", "cond.chance"), flTestNode("c", "reply.chat")},
		[]FlowEdge{{ID: "1", From: "a", Port: "next", To: "b"}, {ID: "2", From: "b", Port: "yes", To: "c"}},
	)
	want := [][4]int{{0, 0, 4, 0}, {15, 0, 7, 1}, {31, 2, 4, 2}}
	if got := PreviewFlow(flow).N; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestPreviewFlowKeepsBranchesApart(t *testing.T) {
	flow := flTestFlow(
		[]FlowNode{flTestNode("a", "cond.chance"), flTestNode("b", "reply.chat"), flTestNode("c", "reply.chat")},
		[]FlowEdge{{ID: "1", From: "a", Port: "yes", To: "b"}, {ID: "2", From: "a", Port: "no", To: "c"}},
	)
	boxes := PreviewFlow(flow).N
	if yes, no := boxes[1], boxes[2]; no[1] <= yes[1]+yes[2] {
		t.Fatalf("no branch %v overlaps yes branch %v", no, yes)
	}
}
