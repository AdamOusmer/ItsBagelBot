// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer_test

import (
	"testing"

	"ItsBagelBot/pkg/importer"
)

func TestNormalizeInstant(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"2026-12-25T05:00:00Z", "2026-12-25T05:00:00Z"},
		{"2026-12-25T05:00:00.000+02:00", "2026-12-25T05:00:00.000+02:00"},
		{"2026-02-30T00:00:00Z", ""},
		{"2026-01-01", "2026-01-01"},
		{"2026-02-30", ""},
		{"Dec 25 2026 12:00:00 AM EST", "2026-12-25T05:00:00.000Z"},
		{"Jan 1 2026 00:00:00 UTC", "2026-01-01T00:00:00.000Z"},
		{"Jul 4 2026 3:00:00 PM PDT", "2026-07-04T22:00:00.000Z"},
		{"Dec 25 2026 EST", "2026-12-25T05:00:00.000Z"},
		{"12/25/2026 12:00:00 AM EST", "2026-12-25T05:00:00.000Z"},
		{"01/01/2026 UTC", "2026-01-01T00:00:00.000Z"},
		{"Dec 25 2026 12:00:00 AM", ""},
		{"12/25/2026", ""},
		{"Dec 25 2026 12:00:00 CET", ""},
		{"Dec 25 2026 12:00:00 BST", ""},
		{"5:00:00 PM EST", ""},
		{"17:00 UTC", ""},
		{"0", ""},
		{"1", ""},
		{"whenever", ""},
		{"", ""},
	}
	for _, c := range cases {
		got, ok := importer.NormalizeInstant(c.in)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("NormalizeInstant(%q) = %q, %v, want %q", c.in, got, ok, c.want)
		}
	}
}

func TestPositional(t *testing.T) {
	cases := []struct {
		n        int
		fallback *string
		want     string
	}{
		{1, nil, "{1}"},
		{30, nil, "{30}"},
		{31, nil, ""},
		{0, nil, ""},
		{1, new("everyone"), "{1|everyone}"},
		{1, new("a|b"), ""},
	}
	for _, c := range cases {
		got, ok := importer.Positional(c.n, c.fallback)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("Positional(%d) = %q, %v, want %q", c.n, got, ok, c.want)
		}
	}
}

func TestSlice(t *testing.T) {
	cases := []struct {
		n, m     *int
		fallback *string
		want     string
	}{
		{new(2), nil, nil, "{2:}"},
		{nil, new(5), nil, "{:5}"},
		{new(2), new(5), nil, "{2:5}"},
		{nil, nil, nil, ""},
		{new(2), nil, new("nothing"), "{2:|nothing}"},
		{new(2), nil, new("a}b"), ""},
		{new(31), nil, nil, ""},
	}
	for _, c := range cases {
		got, ok := importer.Slice(c.n, c.m, c.fallback)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("Slice = %q, %v, want %q", got, ok, c.want)
		}
	}
}

func TestEmit(t *testing.T) {
	cases := []struct {
		concept importer.Concept
		payload *string
		want    string
	}{
		{importer.ConceptUser, nil, "{user}"},
		{importer.ConceptUrlfetch, new("se_weather"), "{urlfetch:se_weather}"},
		{importer.ConceptChoice, new("a,b,c"), "{choice:a,b,c}"},
		{importer.ConceptChoice, new("a,b|c"), ""},
		{importer.ConceptChoice, new("a,b}c"), ""},
		{importer.ConceptCounter, new("deaths|hi"), ""},
	}
	for _, c := range cases {
		if got, ok := importer.Emit(c.concept, c.payload); got != c.want || ok != (c.want != "") {
			t.Errorf("Emit(%q) = %q, %v, want %q", c.concept, got, ok, c.want)
		}
	}
}
