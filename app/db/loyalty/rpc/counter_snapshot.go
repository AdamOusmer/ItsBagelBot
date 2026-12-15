// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"errors"
	"strconv"

	"ItsBagelBot/internal/domain/event/data"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/pkg/bus"
)

func (l *loyaltyRPC) handleCounterGet(ctx context.Context, req loyaltyrpc.Request) loyaltyrpc.Reply {
	if req.ChannelIDs == nil {
		return l.queryCounter(ctx, req, false)
	}
	ids, err := counterChannelIDs(req)
	if err != nil {
		return refuse(domainrpc.CodeInvalid, err.Error())
	}
	rows, err := l.repo.ChannelCounters(ctx, ids)
	if err != nil {
		return l.fail("loyalty counter.get", err)
	}
	channels := make(map[string][]loyaltyrpc.Counter, len(ids))
	for _, id := range req.ChannelIDs {
		channels[id] = []loyaltyrpc.Counter{}
	}
	for _, row := range rows {
		key := strconv.FormatUint(row.UserID, 10)
		channels[key] = append(channels[key], loyaltyrpc.Counter{Name: row.Name, Scope: data.CounterScopeChannel, Value: row.Value})
	}
	return loyaltyrpc.Reply{ChannelCounters: channels}
}

func counterChannelIDs(req loyaltyrpc.Request) ([]uint64, error) {
	if req.UserID != "" || req.Name != "" {
		return nil, errors.New("mixed counter request")
	}
	if len(req.ChannelIDs) == 0 || len(req.ChannelIDs) > data.CounterChunkSize {
		return nil, errors.New("invalid counter batch size")
	}
	ids := make([]uint64, len(req.ChannelIDs))
	for i, raw := range req.ChannelIDs {
		id, err := bus.NonZeroUserID(raw)
		if err != nil || strconv.FormatUint(id, 10) != raw {
			return nil, bus.ErrInvalidUserID
		}
		ids[i] = id
	}
	return ids, nil
}
