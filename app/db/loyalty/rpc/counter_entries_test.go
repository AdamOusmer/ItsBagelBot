// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"testing"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCounterEntriesPageAndSearch(t *testing.T) {
	h := newHarness(t)
	entry := func(owner, viewer uint64, login, name, command string, value int64) {
		require.NoError(t, h.client.CounterEntry.Create().SetUserID(owner).SetName("checkin").SetCommand(command).
			SetViewerID(viewer).SetViewerLogin(login).SetViewerName(name).SetValue(value).Exec(t.Context()))
	}
	entry(2, 10, "top_viewer", "Top_Viewer", "check in", 90)
	entry(2, 11, "xo_mini", "XO_Mini", "check in", 1)
	entry(2, 12, "xoxmini", "ДОМ", "check in", 1)
	entry(2, 13, "", "", "check in", 1)
	entry(2, 0, "", "", "raid", 5)
	entry(3, 11, "xo_mini", "XO_Mini", "check in", 7)
	require.NoError(t, h.client.Balance.Create().SetUserID(2).SetViewerID(13).SetViewerLogin("legacy").Exec(t.Context()))
	require.NoError(t, h.client.Balance.Create().SetUserID(2).SetViewerID(10).SetViewerLogin("renamed").Exec(t.Context()))

	for _, tc := range []struct {
		name  string
		req   loyaltyrpc.Request
		want  []string
		total int64
	}{
		{"first page", loyaltyrpc.Request{Limit: 2}, []string{"10", "0"}, 5},
		{"tied values keep one order across pages", loyaltyrpc.Request{Limit: 2, Offset: 2}, []string{"11", "12"}, 5},
		{"last page", loyaltyrpc.Request{Limit: 2, Offset: 4}, []string{"13"}, 5},
		{"past the end still reports the total", loyaltyrpc.Request{Limit: 2, Offset: 50}, nil, 5},
		{"negative offset starts at the top", loyaltyrpc.Request{Limit: 1, Offset: -4}, []string{"10"}, 5},
		{"search ignores case, the at sign and other channels", loyaltyrpc.Request{Query: " @XO_MINI "}, []string{"11"}, 1},
		{"wildcards are literal", loyaltyrpc.Request{Query: "%"}, nil, 0},
		{"login known only from the standing", loyaltyrpc.Request{Query: "lega"}, []string{"13"}, 1},
		{"stored login wins over the standing", loyaltyrpc.Request{Query: "renamed"}, nil, 0},
		{"command search covers command buckets only", loyaltyrpc.Request{Query: "raid"}, []string{"0"}, 1},
		{"shared reward title matches no viewer", loyaltyrpc.Request{Query: "check in"}, nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.req.UserID, tc.req.Name = "2", "checkin"
			reply := h.call(t, "counter.entries", tc.req)
			var got []string
			for _, e := range reply.Entries {
				got = append(got, e.ViewerID)
			}
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.total, reply.Total)
		})
	}
}
