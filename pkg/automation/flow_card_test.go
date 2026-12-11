// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"reflect"
	"testing"
)

func TestCardFromSummary(t *testing.T) {
	ref := FlowRef{Layer: "automation", ID: "abc"}
	preview := `{"n":[[0,0,4,0],[15,0,4,2]],"e":[[0,1,0]]}`
	got := CardFromSummary(FlowSummary{Ref: ref, Name: "Hug", Enabled: true, Revision: "rev1", Preview: preview})
	want := FlowCard{
		ID: "a-abc", Ref: ref, Name: "Hug", Description: "", When: "", Enabled: true, Revision: "rev1",
		Steps: 2, Preview: FlowPreview{N: [][4]int{{0, 0, 4, 0}, {15, 0, 4, 2}}, E: [][3]int{{0, 1, 0}}}, Deletable: true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestCardFromSummaryEmptyPreview(t *testing.T) {
	ref := FlowRef{Layer: "alert", Alert: "raid"}
	got := CardFromSummary(FlowSummary{Ref: ref, Name: "Raid alert", Enabled: true, Revision: "rev1"})
	if got.Deletable {
		t.Fatalf("alert cards must not be deletable")
	}
	if got.Steps != 0 {
		t.Fatalf("steps got %d want 0", got.Steps)
	}
	if !reflect.DeepEqual(got.Preview, FlowPreview{N: [][4]int{}, E: [][3]int{}}) {
		t.Fatalf("preview got %+v", got.Preview)
	}
}

func TestCardFromSummaryMalformedPreview(t *testing.T) {
	ref := FlowRef{Layer: "command", Name: "hug"}
	got := CardFromSummary(FlowSummary{Ref: ref, Name: "Hug", Enabled: true, Revision: "rev1", Preview: "not json"})
	if !reflect.DeepEqual(got.Preview, FlowPreview{N: [][4]int{}, E: [][3]int{}}) {
		t.Fatalf("preview got %+v", got.Preview)
	}
	if !got.Deletable {
		t.Fatalf("command cards must be deletable")
	}
}
