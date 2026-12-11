// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	"golang.org/x/sync/singleflight"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const (
	liveListTimeout = 4 * time.Second
	liveFlightKey   = "live"
)

var liveFlight singleflight.Group

type liveListReply struct {
	IDs []uint64 `json:"ids"`
}

func (s *Services) readLiveBroadcasterIDs(ctx context.Context) (any, error) {
	reply, err := rpc.Request[liveListReply](ctx, s.RPC, rpc.Call{Subject: s.Config.Subjects.LiveList, Timeout: liveListTimeout})
	if err != nil {
		return nil, err
	}
	return reply.IDs, nil
}

func (s *Services) liveBroadcasterIDs(ctx context.Context) ([]uint64, bool) {
	shared, err, _ := liveFlight.Do(liveFlightKey, func() (any, error) {
		return s.readLiveBroadcasterIDs(context.WithoutCancel(ctx))
	})
	if err != nil {
		return nil, false
	}
	ids, _ := shared.([]uint64)
	return ids, true
}

func (s *Services) userLiveTotal(ctx context.Context, actorID string, liveIDs []uint64) (int64, error) {
	reply, err := rpc.Request[usersrpc.AdminReply](ctx, s.RPC, rpc.Call{
		Subject: s.Config.Subjects.User + ".list",
		Body:    usersrpc.AdminRequest{ActorID: actorID, Page: 1, Limit: 1, OnlyLive: true, LiveIDs: liveIDs},
		Timeout: rpc.ReadTimeout,
	})
	return int64(reply.Total), err
}

func (s *Services) LiveUserCount(ctx context.Context, userID string) *int64 {
	ids, known := s.liveBroadcasterIDs(ctx)
	if !known {
		return nil
	}
	total, err := s.userLiveTotal(ctx, userID, ids)
	if err != nil {
		return nil
	}
	return &total
}
