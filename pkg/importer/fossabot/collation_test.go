// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fossabot

import (
	"slices"
	"testing"

	"ItsBagelBot/pkg/importer"
)

func TestRowOrderMatchesICURootCollation(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		row  func(value string) doc
		read func(res importer.ParseResult) []string
		want []string
	}{
		{
			"punctuation, symbols and digits sort before letters, a prefix before its extensions",
			[]string{"b", "ab", "a1", "a$", "a+", "a#", "a@", "a.", "a!", "a-", "a_", "a"},
			func(value string) doc { return fbRow(doc{"id": value, "name": value}) },
			namesOf,
			[]string{"a", "a_", "a-", "a!", "a.", "a@", "a#", "a+", "a$", "a1", "ab", "b"},
		},
		{
			"the id breaks a name tie: lowercase first, accents after the base letter",
			[]string{"B", "á", "A", "c", "a", "b"},
			func(value string) doc { return fbRow(doc{"id": value, "name": "same", "response": "r " + value}) },
			func(res importer.ParseResult) []string {
				var ids []string
				for _, responses := range responsesOf(res) {
					ids = append(ids, responses[0][2:])
				}
				return ids
			},
			[]string{"a", "A", "á", "b", "B", "c"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rows []doc
			for _, value := range tc.in {
				rows = append(rows, tc.row(value))
			}
			if got := tc.read(mustParse(t, feed(rows...))); !slices.Equal(got, tc.want) {
				t.Fatalf("order = %q, want %q", got, tc.want)
			}
		})
	}
}
