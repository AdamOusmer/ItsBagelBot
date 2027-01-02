// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"testing"
	"time"

	"ItsBagelBot/app/twitch/sesame/engine"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/pkg/bus"

	"github.com/stretchr/testify/require"
)

func TestStreamRPCRecordsAndLists(t *testing.T) {
	h := newHarness(t)
	client := engine.NewLoyaltyRPC(h.nc, "loyalty")
	started := time.Now().Add(-2 * time.Hour).UnixMilli()
	ended := started + time.Hour.Milliseconds()
	change := engine.StreamChange{BroadcasterID: 2, AccountCreatedAt: 9, Live: true, AtMs: started}
	require.NoError(t, client.RecordStream(t.Context(), change))
	change.Live, change.AtMs = false, ended
	require.NoError(t, client.RecordStream(t.Context(), change))

	list := listStreams(t, h, "2")
	require.Equal(t, loyaltyrpc.StreamList{Streams: []loyaltyrpc.StreamSession{{StartedAtMs: started, EndedAtMs: ended}}}, list)
	require.Equal(t, loyaltyrpc.StreamList{Streams: []loyaltyrpc.StreamSession{}}, listStreams(t, h, "3"))
}

func TestStreamRPCRefusesIncompleteRequests(t *testing.T) {
	h := newHarness(t)
	client := engine.NewLoyaltyRPC(h.nc, "loyalty")
	requireRPCCode(t, client.RecordStream(t.Context(), engine.StreamChange{AccountCreatedAt: 9, AtMs: 1}), domainrpc.CodeInvalid)
	requireRPCCode(t, client.RecordStream(t.Context(), engine.StreamChange{BroadcasterID: 2, AtMs: 1}), domainrpc.CodeInvalid)
	_, err := bus.RequestJSONTimeout[loyaltyrpc.StreamList](t.Context(), h.nc, "loyalty."+loyaltyrpc.VerbStreamList, loyaltyrpc.StreamListRequest{}, 3*time.Second)
	requireRPCCode(t, err, domainrpc.CodeInvalid)
}

func listStreams(t *testing.T, h *harness, channel string) loyaltyrpc.StreamList {
	t.Helper()
	list, err := bus.RequestJSONTimeout[loyaltyrpc.StreamList](t.Context(), h.nc, "loyalty."+loyaltyrpc.VerbStreamList, loyaltyrpc.StreamListRequest{UserID: channel}, 3*time.Second)
	require.NoError(t, err)
	return list
}
