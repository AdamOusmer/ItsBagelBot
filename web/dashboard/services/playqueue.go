// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strconv"
	"time"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	"ItsBagelBot/pkg/playqueue"

	"ItsBagelBot/web/console/platform/resilience"
	"ItsBagelBot/web/console/platform/rpc"
)

var playQueueBreaker = resilience.NewBreaker(3, 5*time.Second)

func (s *Services) PlayQueue(ctx context.Context, userID string, rows int) (playqueue.Snapshot, error) {
	channel, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return playqueue.Snapshot{}, err
	}
	return resilience.Do(ctx, playQueueBreaker, valkeyGuardTimeout, func(ctx context.Context) (playqueue.Snapshot, error) {
		return playqueue.NewStore(s.Valkey).Snapshot(ctx, channel, rows)
	})
}

func (s *Services) CommandPlayQueue(ctx context.Context, verb string, request drawrpc.QueueRequest) error {
	request.Source = dashboardSource
	reply, err := rpc.Reply[drawrpc.QueueReply](ctx, s.RPC, rpc.Call{Subject: drawrpc.QueuePrefix + "." + verb, Body: request, Timeout: drawTimeout})
	if err != nil {
		return err
	}
	return settleDraw(reply.Refusal, reply.Reason, reply.Done)
}
