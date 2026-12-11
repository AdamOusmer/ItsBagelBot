// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"strings"
	"testing"
)

func TestFlowRouteIDRoundTrips(t *testing.T) {
	refs := []FlowRef{
		{Layer: "automation", ID: "0f8c-aa11"},
		{Layer: "command", Name: "hug"},
		{Layer: "command", Name: "café & co/1"},
		{Layer: "alert", Alert: "raid"},
	}
	for _, ref := range refs {
		t.Run(ref.Layer, func(t *testing.T) {
			got, ok := ParseFlowRouteID(FlowRouteID(ref))
			if !ok {
				t.Fatalf("round trip rejected for %+v", ref)
			}
			if !reflect.DeepEqual(got, ref) {
				t.Fatalf("got %+v want %+v", got, ref)
			}
		})
	}
}

func TestFlowRouteIDKeepsOnePathSegment(t *testing.T) {
	if id := FlowRouteID(FlowRef{Layer: "command", Name: "a/b"}); strings.Contains(id, "/") {
		t.Fatalf("route id %q contains a slash", id)
	}
}

func TestParseFlowRouteIDRejects(t *testing.T) {
	for _, id := range []string{"", "x", "a-", "l-nothing", "q-1", "c-%E0%A4%A", "new"} {
		t.Run(id, func(t *testing.T) {
			if _, ok := ParseFlowRouteID(id); ok {
				t.Fatalf("expected rejection for %q", id)
			}
		})
	}
}

func TestFlowKey(t *testing.T) {
	cases := []struct {
		ref  FlowRef
		want string
	}{
		{FlowRef{Layer: "automation", ID: "abc"}, "automation:abc"},
		{FlowRef{Layer: "command", Name: "hug"}, "command:hug"},
		{FlowRef{Layer: "alert", Alert: "raid"}, "alert:raid"},
	}
	for _, tc := range cases {
		if got := FlowKey(tc.ref); got != tc.want {
			t.Fatalf("got %q want %q", got, tc.want)
		}
	}
}
