// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"time"

	"ItsBagelBot/app/db/loyalty/repository"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	"ItsBagelBot/pkg/bus"
)

func (l *loyaltyRPC) subscribeStreams(w bus.RPCWiring, prefix string) error {
	if err := bus.Serve(w, prefix+"."+loyaltyrpc.VerbStreamRecord, l.handleStreamRecord); err != nil {
		return err
	}
	return bus.Serve(w, prefix+"."+loyaltyrpc.VerbStreamList, l.handleStreamList)
}

func (l *loyaltyRPC) handleStreamRecord(ctx context.Context, req loyaltyrpc.StreamRecordRequest) loyaltyrpc.StreamRecorded {
	userID, err := bus.NonZeroUserID(req.UserID)
	if err != nil {
		return loyaltyrpc.StreamRecorded{Refusal: invalidStandings(err)}
	}
	recorded, err := l.repo.RecordStream(ctx, repository.StreamChange{
		UserID: userID, AccountCreatedAt: req.AccountCreatedAt, Live: req.Live, At: time.UnixMilli(req.AtMs),
	})
	if err != nil {
		return loyaltyrpc.StreamRecorded{Refusal: l.fail("loyalty stream.record", err).Refusal}
	}
	return loyaltyrpc.StreamRecorded{Recorded: recorded}
}

func (l *loyaltyRPC) handleStreamList(ctx context.Context, req loyaltyrpc.StreamListRequest) loyaltyrpc.StreamList {
	userID, err := bus.NonZeroUserID(req.UserID)
	if err != nil {
		return loyaltyrpc.StreamList{Refusal: invalidStandings(err)}
	}
	rows, err := l.repo.StreamHistory(ctx, userID)
	if err != nil {
		return loyaltyrpc.StreamList{Refusal: l.fail("loyalty stream.list", err).Refusal}
	}
	streams := make([]loyaltyrpc.StreamSession, len(rows))
	for i, row := range rows {
		streams[i] = loyaltyrpc.StreamSession{
			StartedAtMs: row.StartedAtMs, EndedAtMs: row.EndedAtMs,
			Messages: row.Messages, Answered: row.Answered, Redemptions: row.Redemptions, Points: row.Points,
		}
	}
	return loyaltyrpc.StreamList{Streams: streams}
}
