// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"testing"

	"ItsBagelBot/internal/domain/event/data"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"github.com/stretchr/testify/require"
)

func TestCounterGetScopesChannelSnapshots(t *testing.T) {
	h := newHarness(t)
	for _, row := range []struct {
		id   uint64
		name string
	}{{1, data.CounterEventsProcessed}, {1, "custom"}, {1, data.CounterTrialAnswered}, {2, data.CounterCommandsAnswered}} {
		h.client.Counter.Create().SetUserID(row.id).SetName(row.name).SetValue(data.MaxCounter).ExecX(t.Context())
	}
	reply := h.call(t, loyaltyrpc.VerbCounterGet, loyaltyrpc.Request{ChannelIDs: []string{"1", "9"}})
	require.Equal(t, map[string][]loyaltyrpc.Counter{
		"1": {{Name: data.CounterEventsProcessed, Scope: data.CounterScopeChannel, Value: data.MaxCounter}},
		"9": {},
	}, reply.ChannelCounters)
	for _, req := range []loyaltyrpc.Request{
		{ChannelIDs: []string{"0"}}, {ChannelIDs: []string{"1", "bad"}},
		{ChannelIDs: []string{"9"}, UserID: "1"},
		{ChannelIDs: make([]string, data.CounterChunkSize+1)},
	} {
		requireRefused(t, h.call(t, loyaltyrpc.VerbCounterGet, req))
	}
}
