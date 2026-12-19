// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"testing"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/bus/bustest"
	"ItsBagelBot/pkg/songqueue"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestSongRolloutNeedsBothRoutes(t *testing.T) {
	nc := bustest.NATS(t)
	client := songqueue.Client{NC: nc, Subject: "rpc.gossip.spotify.requests"}
	w := bus.RPCWiring{NC: nc, Queue: "gossip", Log: zap.NewNop()}
	require.Error(t, client.CheckRollout(t.Context()))
	o := songqueue.SpotifyQueueObserver{Policy: songChannels{nc}.policy}
	require.NoError(t, bus.Serve(w, client.Subject, o.Handle))
	require.Error(t, client.CheckRollout(t.Context()))
	require.NoError(t, bus.Serve(w, songqueue.ChannelSubject, func(_ context.Context, req songqueue.ChannelRequest) songqueue.ChannelReply {
		return songqueue.ChannelReply{Ready: req.Probe && req.Channel == 0 && req.Payment == nil}
	}))
	require.NoError(t, client.CheckRollout(t.Context()))
}
