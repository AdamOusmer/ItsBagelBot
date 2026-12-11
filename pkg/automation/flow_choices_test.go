// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"testing"
)

func TestRecipeOptionsExcludesCurrentRecipe(t *testing.T) {
	recipes := []RecipeChoice{{ID: "one", Name: "First"}, {ID: "two", Name: "Second"}}
	first, second := ChoiceOption{Value: "one", Label: "First"}, ChoiceOption{Value: "two", Label: "Second"}
	cases := []struct {
		current string
		want    []ChoiceOption
	}{
		{"one", []ChoiceOption{second}},
		{"", []ChoiceOption{first, second}},
	}
	for _, tc := range cases {
		if got := RecipeOptions(recipes, tc.current); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("current %q: got %+v want %+v", tc.current, got, tc.want)
		}
	}
}

func TestUnavailable(t *testing.T) {
	if got := Unavailable(""); !reflect.DeepEqual(got, ChoiceList{Options: []ChoiceOption{}, Problem: "unavailable"}) {
		t.Fatalf("got %+v", got)
	}
	if got := Unavailable("keyRejected"); !reflect.DeepEqual(got, ChoiceList{Options: []ChoiceOption{}, Problem: "keyRejected"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestUnnamedChoiceLookups(t *testing.T) {
	nodes := []FlowNode{
		{Type: "twitch.reward", Config: FlowConfig{"reward": "r1"}},
		{Type: "twitch.reward", Config: FlowConfig{"reward": "gone"}},
		{Type: "twitch.reward", Config: FlowConfig{"reward": "r1", "rewardTitle": "Kept"}},
		{Type: "reply.chat", Config: FlowConfig{"message": "hi"}},
	}
	got := UnnamedChoiceLookups(nodes)
	if len(got) != 2 {
		t.Fatalf("got %d lookups want 2: %+v", len(got), got)
	}
	for i, want := range []NamedLookup{{Source: "rewards", Value: "r1", NameKey: "rewardTitle"}, {Source: "rewards", Value: "gone", NameKey: "rewardTitle"}} {
		unlinked := got[i]
		unlinked.Node = nil
		if unlinked != want {
			t.Fatalf("lookup %d got %+v want %+v", i, got[i], want)
		}
	}
	if got[0].Node != &nodes[0] || got[1].Node != &nodes[1] {
		t.Fatalf("lookups must point back at the node")
	}
}

func TestUnnamedChoiceLookupsIgnoresUnnamedSources(t *testing.T) {
	nodes := []FlowNode{{Type: "reply.lights", Config: FlowConfig{"scene": "7"}}, {Type: "reply.counter", Config: FlowConfig{"counter": "deaths"}}}
	if got := UnnamedChoiceLookups(nodes); len(got) != 0 {
		t.Fatalf("got %+v want none", got)
	}
}
