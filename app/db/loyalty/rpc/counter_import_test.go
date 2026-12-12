// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"testing"

	"ItsBagelBot/internal/domain/event/data"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCounterImportPreservesConcurrentRedemptionAndZero(t *testing.T) {
	h := newHarness(t)
	req := loyaltyrpc.Request{UserID: "2", Name: "visits", Scope: "viewer_command", Command: "Check In"}
	h.call(t, "counter.create", req)
	req.Entries = []loyaltyrpc.CounterEntry{
		{ViewerID: "7", ViewerLogin: "sender", Value: data.MaxCounter},
		{ViewerID: "8", ViewerLogin: "receiver", Value: 42},
		{ViewerID: "9", ViewerLogin: "other", Value: 0},
	}
	preview := h.call(t, loyaltyrpc.VerbCounterImport, req)
	require.True(t, preview.Found)
	require.Empty(t, h.call(t, "counter.entries", loyaltyrpc.Request{UserID: "2", Name: req.Name}).Entries)

	live := loyaltyrpc.Request{UserID: "2", Name: req.Name, ViewerID: "8", Command: "check in", CounterValue: "1"}
	require.True(t, h.call(t, "counter.set", live).Found)
	req.Apply = true
	result := h.call(t, loyaltyrpc.VerbCounterImport, req)
	require.Equal(t, []loyaltyrpc.CounterEntry{{ViewerID: "8", Value: 1}}, result.Entries)

	req.Entries[2].Value = 13
	retry := h.call(t, loyaltyrpc.VerbCounterImport, req)
	require.Len(t, retry.Entries, 3)
	for id, value := range map[string]int64{"7": data.MaxCounter, "8": 1, "9": 0} {
		live.ViewerID = id
		assert.Equal(t, value, h.call(t, "counter.get", live).Counter.Value)
	}
	live.ViewerID, live.Command = "7", "other reward"
	assert.Zero(t, h.call(t, "counter.get", live).Counter.Value)
}

func TestCounterImportRefusesUnsafeTargets(t *testing.T) {
	h := newHarness(t)
	entry := loyaltyrpc.CounterEntry{ViewerID: "7", ViewerLogin: "sender", Value: 5}
	for _, tc := range []struct {
		scope, command string
		rows           []loyaltyrpc.CounterEntry
	}{
		{"channel", "", []loyaltyrpc.CounterEntry{entry}},
		{"viewer_command", "", []loyaltyrpc.CounterEntry{entry}},
		{"viewer", "", []loyaltyrpc.CounterEntry{entry, entry}},
		{"viewer", "", []loyaltyrpc.CounterEntry{{ViewerID: "0", ViewerLogin: "sender", Value: 1}}},
		{"viewer", "", []loyaltyrpc.CounterEntry{{ViewerID: "7", ViewerLogin: "sender", Value: -1}}},
	} {
		req := loyaltyrpc.Request{UserID: "2", Name: "visits" + tc.scope, Scope: tc.scope, Command: tc.command}
		h.call(t, "counter.create", req)
		req.Entries, req.Apply = tc.rows, true
		requireRefused(t, h.call(t, loyaltyrpc.VerbCounterImport, req))
	}
}
