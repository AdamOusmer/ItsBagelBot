// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package nightbot

import (
	"slices"
	"strings"
	"testing"
)

func rawsOf(text string) []string {
	var raws []string
	for _, token := range ScanTokens(text) {
		raws = append(raws, token.Raw)
	}
	return raws
}

func TestScanTokens(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		raws     []string
		wantText string
	}{
		{
			name:     "nested composites yield only leaves in source order",
			text:     "$(eval (x) $(USER)) $(query) $(unknown(a(b)))",
			raws:     []string{"$(USER)", "$(query)", "$(unknown(a(b)))"},
			wantText: "$(eval (x) {user}) {args} $(unknown(a(b)))",
		},
		{
			name:     "unmatched groups preserve text around balanced leaves",
			text:     ") $(missing $(user) $(bad $(query) tail",
			raws:     []string{"$(user)", "$(query)"},
			wantText: ") $(missing {user} $(bad {args} tail",
		},
		{
			name: "dense unmatched prefixes do not yield tokens",
			text: strings.Repeat("$(", 60000),
			raws: nil,
		},
		{
			name: "deep composites do not rescan suffixes",
			text: strings.Repeat("$(", 60000) + "user" + strings.Repeat(")", 60000),
			raws: []string{"$(user)"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rawsOf(tc.text); !slices.Equal(got, tc.raws) {
				t.Errorf("tokens = %q, want %q", got, tc.raws)
			}
			if tc.wantText == "" {
				return
			}
			res := mustParse(t, doc{"commands": []any{cmdRow(doc{"message": tc.text})}})
			if got := res.Manifest.Commands[0].Responses[0]; got != tc.wantText {
				t.Errorf("text = %q, want %q", got, tc.wantText)
			}
		})
	}
}
