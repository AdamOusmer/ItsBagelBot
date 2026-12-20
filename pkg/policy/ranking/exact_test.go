// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package ranking_test

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"testing"

	"bagel.local/policy/ranking"
)

func TestExactSongRequests(t *testing.T) {
	track := ranking.Item{Track: ranking.Track{ID: "one", Name: "Song", Artists: []string{"Artist"}}}
	other := track
	other.ID = "two"
	blocked := track
	blocked.Playable = new(false)
	for _, tc := range []struct {
		name, query string
		items       []ranking.Item
		want        []ranking.Track
		hits        int
	}{
		{"exact", " artist - song ", []ranking.Item{track}, []ranking.Track{track.Track}, 1},
		{"title only", "Song", []ranking.Item{track}, nil, 0},
		{"different artist", "Other - Song", []ranking.Item{track}, nil, 1},
		{"ambiguous", "Artist - Song", []ranking.Item{track, other}, nil, 1},
		{"unplayable", "Artist - Song", []ranking.Item{blocked}, nil, 1},
		{"missing metadata", "Artist - Song", []ranking.Item{{}}, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clean := ranking.Clean(tc.query)
			hits := 0
			lookup := func(_ context.Context, q url.Values) (ranking.Page, error) {
				hits++
				if !reflect.DeepEqual(q, url.Values{"q": {clean}, "type": {"track"}, "limit": {"10"}}) {
					t.Fatalf("unexpected lookup %v", q)
				}
				return ranking.Page{Tracks: tc.items}, nil
			}
			got, err := ranking.Search(t.Context(), ranking.Request{Query: clean, Limit: 1, Lookup: lookup})
			if err != nil || hits != tc.hits {
				t.Fatalf("got %d calls and error %v", hits, err)
			}
			if !reflect.DeepEqual(got, ranking.Result{ResolvedAs: "text", Tracks: tc.want}) {
				t.Fatalf("result = %+v", got)
			}
			if (ranking.CacheKey(clean) == "") != (tc.hits == 0) {
				t.Fatal("cache eligibility disagrees with lookup")
			}
		})
	}
}

func TestLookupFailure(t *testing.T) {
	failed := errors.New("catalog unavailable")
	_, err := ranking.Search(t.Context(), ranking.Request{Query: "Artist - Song", Limit: 1, Lookup: func(context.Context, url.Values) (ranking.Page, error) {
		return ranking.Page{}, failed
	}})
	if !errors.Is(err, failed) {
		t.Fatalf("got %v", err)
	}
}

func TestLookupPrerequisites(t *testing.T) {
	req := ranking.Request{Query: "Artist - Song", Limit: 1}
	if _, err := ranking.Search(t.Context(), req); err == nil {
		t.Fatal("missing lookup succeeded")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req.Lookup = func(context.Context, url.Values) (ranking.Page, error) {
		t.Fatal("queried a cancelled request")
		return ranking.Page{}, nil
	}
	if _, err := ranking.Search(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled lookup returned %v", err)
	}
}
