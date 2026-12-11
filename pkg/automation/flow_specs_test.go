// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"slices"
	"testing"
)

func TestSpecForKinds(t *testing.T) {
	cases := map[string]string{
		"twitch.chat.command": "trigger",
		"cond.chance":         "condition",
		"reply.chat":          "reply",
	}
	for nodeType, kind := range cases {
		spec := SpecFor(nodeType)
		if spec == nil || spec.Kind != kind {
			t.Fatalf("%s: got %+v want kind %q", nodeType, spec, kind)
		}
	}
	if SpecFor("nope") != nil {
		t.Fatalf("unknown type must return nil")
	}
}

func TestOutputsForStaticTables(t *testing.T) {
	cases := []struct {
		nodeType string
		want     []string
	}{
		{"reply.chat", []string{"next"}},
		{"cond.chance", []string{"yes", "no"}},
		{"reply.stop", []string{}},
		{"reply.points_spend", []string{"enough", "notEnough"}},
		{"reply.loop", []string{"body", "done"}},
		{"reply.http_get", []string{"ok", "failure"}},
	}
	for _, tc := range cases {
		got := OutputsFor(SpecFor(tc.nodeType), nil)
		if !slices.Equal(got, tc.want) {
			t.Fatalf("%s: got %v want %v", tc.nodeType, got, tc.want)
		}
	}
}

func TestOutputsForRandomPaths(t *testing.T) {
	spec := SpecFor("reply.random")
	cases := []struct {
		paths string
		want  []string
	}{
		{"", []string{"p1", "p2"}},
		{"3", []string{"p1", "p2", "p3"}},
		{"5", []string{"p1", "p2", "p3", "p4", "p5"}},
		{"9", []string{"p1", "p2"}},
	}
	for _, tc := range cases {
		node := &FlowNode{Config: FlowConfig{}}
		if tc.paths != "" {
			node.Config["paths"] = tc.paths
		}
		if got := OutputsFor(spec, node); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("paths %q: got %v want %v", tc.paths, got, tc.want)
		}
	}
}

func TestIsSecondPort(t *testing.T) {
	spec := SpecFor("cond.chance")
	if IsSecondPort(spec, nil, "yes") {
		t.Fatal("yes must not be the second port")
	}
	if !IsSecondPort(spec, nil, "no") {
		t.Fatal("no must be the second port")
	}
}

func TestNewFlow(t *testing.T) {
	got := NewFlow("Hug")
	want := Flow{ID: "new", Name: "Hug", Enabled: true, Nodes: []FlowNode{}, Edges: []FlowEdge{}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestUsesPremiumSteps(t *testing.T) {
	plain := Flow{Nodes: []FlowNode{{Type: "reply.chat"}}}
	if UsesPremiumSteps(plain) {
		t.Fatal("reply.chat is not premium")
	}
	premium := Flow{Nodes: []FlowNode{{Type: "reply.chat"}, {Type: "reply.speak"}}}
	if !UsesPremiumSteps(premium) {
		t.Fatal("reply.speak is premium")
	}
}
