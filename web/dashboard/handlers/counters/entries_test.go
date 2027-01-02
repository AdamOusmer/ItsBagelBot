// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/pkg/codec"
)

func TestCounterPagePagesAndSearchesEntries(t *testing.T) {
	g := sourceRig(t, `{"commands":[]}`)
	sub := g.Svc.Config.Subjects.Loyalty
	g.Answer(t, sub+".counter.list", `{"counters":[{"name":"visits","scope":"viewer","value":"0"}]}`)
	g.Answer(t, sub+".counter.entries", `{"entries":[{"viewer_id":"7","viewer_login":"alice","value":"1"}],"total":51}`)
	for _, tc := range []struct {
		query   string
		page    int
		search  string
		offsets []int
	}{
		{"", 1, "", []int{0}},
		{"&page=2&q=+Ali+", 2, "Ali", []int{25}},
		{"&page=3", 3, "", []int{50}},
		{"&page=9", 3, "", []int{200, 50}},
		{"&page=-4", 1, "", []int{0}},
		{"&page=nope", 1, "", []int{0}},
	} {
		t.Run(tc.query, func(t *testing.T) {
			before := len(g.Seen(sub + ".counter.entries"))
			page := g.Client.Get("/counters?c=visits" + tc.query).AssertOK().AssertInertia("Counters")
			require.Equal(t, tc.page, page.Prop[int]("entryPage"))
			require.Equal(t, 51, page.Prop[int]("entryTotal"))
			require.Equal(t, tc.search, page.Prop[string]("entrySearch"))
			var offsets []int
			for _, raw := range g.Seen(sub + ".counter.entries")[before:] {
				var req loyaltyrpc.Request
				require.NoError(t, codec.Unmarshal([]byte(raw), &req))
				require.Equal(t, tc.search, req.Query)
				offsets = append(offsets, req.Offset)
			}
			require.Equal(t, tc.offsets, offsets)
		})
	}
}
