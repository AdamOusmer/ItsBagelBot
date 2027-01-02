// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"strconv"
	"time"

	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"

	"github.com/nats-io/nats.go"
)

const loyaltyCounterRPCTimeout = 2 * time.Second

type loyaltyCounterReader interface {
	snapshot(ctx context.Context, ids []uint64) (map[uint64][]projection.CounterValue, error)
	board(ctx context.Context, name string, limit int) ([]loyaltyrpc.CounterRank, bool)
}

type loyaltyCounters struct {
	request func(ctx context.Context, subject string, req loyaltyrpc.Request) (loyaltyrpc.Reply, error)
	prefix  string
}

func newLoyaltyCounters(nc *nats.Conn, prefix string) *loyaltyCounters {
	return &loyaltyCounters{
		request: func(ctx context.Context, subject string, req loyaltyrpc.Request) (loyaltyrpc.Reply, error) {
			return bus.RequestJSONTimeout[loyaltyrpc.Reply](ctx, nc, subject, req, loyaltyCounterRPCTimeout)
		},
		prefix: prefix,
	}
}

func (l *loyaltyCounters) snapshot(ctx context.Context, ids []uint64) (map[uint64][]projection.CounterValue, error) {
	seeds := make(map[uint64][]projection.CounterValue, len(ids))
	if len(ids) == 1 {
		values, err := l.singleSnapshot(ctx, ids[0])
		seeds[ids[0]] = values
		return seeds, err
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = strconv.FormatUint(id, 10)
	}
	reply, ok := l.call(ctx, loyaltyrpc.VerbCounterGet, loyaltyrpc.Request{ChannelIDs: keys})
	if !ok {
		return nil, errLiveSeedRead
	}
	for i, id := range ids {
		rows := reply.ChannelCounters[keys[i]]
		if rows == nil {
			return nil, errLiveSeedRead
		}
		totals := make(map[projection.CounterName]int64, len(rows))
		for _, row := range rows {
			totals[projection.CounterName(row.Name)] = row.Value
		}
		seeds[id] = liveScopeFor(id).values(totals)
	}
	return seeds, nil
}

func (l *loyaltyCounters) singleSnapshot(ctx context.Context, id uint64) ([]projection.CounterValue, error) {
	scope := liveScopeFor(id)
	uid := strconv.FormatUint(id, 10)
	totals := make(map[projection.CounterName]int64, len(scope.names))
	for _, name := range scope.names {
		reply, ok := l.call(ctx, loyaltyrpc.VerbCounterGet, loyaltyrpc.Request{UserID: uid, Name: string(name)})
		if !ok {
			return nil, errLiveSeedRead
		}
		totals[name] = foundValue(reply)
	}
	return scope.values(totals), nil
}

func foundValue(reply loyaltyrpc.Reply) int64 {
	if !reply.Found || reply.Counter == nil {
		return 0
	}
	return reply.Counter.Value
}

func (l *loyaltyCounters) board(ctx context.Context, name string, limit int) ([]loyaltyrpc.CounterRank, bool) {
	reply, ok := l.call(ctx, loyaltyrpc.VerbCounterBoard, loyaltyrpc.Request{UserID: "0", Name: name, Limit: limit})
	return reply.Board, ok
}

func (l *loyaltyCounters) call(ctx context.Context, verb loyaltyrpc.Verb, req loyaltyrpc.Request) (loyaltyrpc.Reply, bool) {
	reply, err := l.request(ctx, l.prefix+"."+string(verb), req)
	if err != nil {
		return loyaltyrpc.Reply{}, false
	}
	return reply, true
}
