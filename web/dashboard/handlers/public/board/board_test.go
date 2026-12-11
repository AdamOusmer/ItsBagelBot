// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package board_test

import (
	"context"
	"strings"
	"testing"

	"ItsBagelBot/web/dashboard/handlers/public/board"
	"ItsBagelBot/web/dashboard/services"
)

func TestCanonicalLocation(t *testing.T) {
	tests := []struct{ name, query, want string }{
		{"already canonical", "q=42&page=2", ""},
		{"padded id trims", "q=+42+", "/somechannel?q=42"},
		{"leading zeros are stripped", "q=007", "/somechannel?q=7"},
		{"all-zero id drops the param", "q=000", "/somechannel"},
		{"uppercase login lowercases", "q=V8", "/somechannel?q=v8"},
		{"at-prefixed mixed-case login", "q=%40CrumbCatcher", "/somechannel?q=crumbcatcher"},
		{"spaces and at signs strip", "q=%20%40%40Otter%20", "/somechannel?q=otter"},
		{"digit-led login stays a login", "q=12AB", "/somechannel?q=12ab"},
		{"invalid text trims without lowercasing", "q=+Caf%C3%A9+", "/somechannel?q=Caf%C3%A9"},
		{"invalid text is cut to 26", "q=" + strings.Repeat("a", 30), "/somechannel?q=" + strings.Repeat("a", 26)},
		{"id is cut to 21", "q=" + strings.Repeat("9", 30), "/somechannel?q=" + strings.Repeat("9", 21)},
		{"25 character login is kept", "q=" + strings.Repeat("A", 25), "/somechannel?q=" + strings.Repeat("a", 25)},
		{"empty search drops the param", "q=", "/somechannel"},
		{"page 1 drops the param", "page=1", "/somechannel"},
		{"zero-padded page normalizes", "page=02", "/somechannel?page=2"},
		{"malformed page drops the param", "page=abc", "/somechannel"},
		{"negative page drops the param", "page=-3", "/somechannel"},
		{"page past the cap clamps", "page=999", "/somechannel?page=399"},
		{"other params survive in order", "q=42+&lang=fr&page=1", "/somechannel?lang=fr&q=42"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := board.CanonicalLocation("/somechannel", board.ParseQuery(tt.query))
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			if got == "" {
				return
			}
			_, target, _ := strings.Cut(got, "?")
			if again := board.CanonicalLocation("/somechannel", board.ParseQuery(target)); again != "" {
				t.Fatalf("target %q redirects again to %q", got, again)
			}
		})
	}
}

func rows(count int) []services.PublicStanding {
	out := make([]services.PublicStanding, count)
	for i := range out {
		out[i] = services.PublicStanding{ViewerID: "v", Rank: int64(i + 1)}
	}
	return out
}

func TestLoad(t *testing.T) {
	const viewers = 87
	fetch := func(requests *[]board.PageRequest) board.FetchPage {
		return func(_ context.Context, req board.PageRequest) (board.PageReply, error) {
			*requests = append(*requests, req)
			start := min(req.Offset, viewers)
			return board.PageReply{Rows: rows(min(req.Limit, viewers-start)), Total: viewers}, nil
		}
	}
	tests := []struct {
		name      string
		params    board.Params
		want      board.View
		requests  int
		firstSeen int
	}{
		{"default board lists ranks 4 to 18", board.Params{Page: 1}, board.View{Page: 1, Pages: 6, Range: board.Range{From: 4, To: 18, Total: 87}}, 1, 3},
		{"page 2 starts at rank 19", board.Params{Page: 2}, board.View{Page: 2, Pages: 6, Range: board.Range{From: 19, To: 33, Total: 87}}, 1, 18},
		{"page past the end falls back to the last", board.Params{Page: 99}, board.View{Page: 6, Pages: 6, Range: board.Range{From: 79, To: 87, Total: 87}}, 2, 78},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests []board.PageRequest
			view, err := board.Load(context.Background(), tt.params, fetch(&requests))
			if err != nil {
				t.Fatal(err)
			}
			if [3]any{view.Page, view.Pages, view.Range} != [3]any{tt.want.Page, tt.want.Pages, tt.want.Range} {
				t.Fatalf("got %+v, want %+v", view, tt.want)
			}
			if len(requests) != tt.requests || requests[len(requests)-1].Offset != tt.firstSeen {
				t.Fatalf("requests %+v", requests)
			}
		})
	}
}

func TestSearchable(t *testing.T) {
	tests := []struct {
		query string
		want  bool
	}{
		{"v5", true}, {"2", true}, {strings.Repeat("9", 20), true}, {strings.Repeat("9", 21), false},
		{"a-b", false}, {"café", false}, {strings.Repeat("a", 26), false},
	}
	for _, tt := range tests {
		if got := board.IsSearchable(tt.query); got != tt.want {
			t.Errorf("IsSearchable(%q) = %v", tt.query, got)
		}
	}
}

func TestCleanQueryStripsJSWhitespaceAndAt(t *testing.T) {
	bom, nbsp, emSpace, ideographic, lineSep := string(rune(0xfeff)), string(rune(0xa0)), string(rune(0x2003)), string(rune(0x3000)), string(rune(0x2028))
	tests := []struct{ raw, want string }{
		{bom + "@v5", "v5"}, {"\v @ v5" + nbsp, "v5"}, {"@@" + emSpace + ideographic + "v5" + lineSep, "v5"}, {"007", "7"},
	}
	for _, tt := range tests {
		if got := board.CleanQuery(tt.raw); got != tt.want {
			t.Errorf("CleanQuery(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
