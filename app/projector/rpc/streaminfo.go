// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"strconv"
	"time"

	projectorrpc "ItsBagelBot/internal/domain/rpc/projector"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/monitor"

	"github.com/nats-io/nats.go"
	"github.com/newrelic/go-agent/v3/newrelic"
	"go.uber.org/zap"
)

type streamInfoRPC struct {
	store *projection.Store
	log   *zap.Logger
}

type StreamInfoDeps struct {
	NC         *nats.Conn
	Store      *projection.Store
	Subject    string
	QueueGroup string
	App        *newrelic.Application
	Log        *zap.Logger
}

func SubscribeStreamInfo(d StreamInfoDeps) error {
	s := &streamInfoRPC{store: d.Store, log: d.Log}
	return bus.QueueSubscribeJSON[projectorrpc.StreamInfoRequest, projectorrpc.StreamInfoReply](
		d.NC, d.Subject, d.QueueGroup, 1500*time.Millisecond, d.App, d.Log, s.handleGet)
}

func (s *streamInfoRPC) handleGet(ctx context.Context, req projectorrpc.StreamInfoRequest) projectorrpc.StreamInfoReply {
	log := monitor.TxnLogger(ctx, s.log)
	id, err := strconv.ParseUint(req.BroadcasterID, 10, 64)
	if err != nil {
		return projectorrpc.StreamInfoReply{BroadcasterID: req.BroadcasterID, Error: "bad request"}
	}
	state, err := s.store.GetStreamLive(ctx, id)
	if err != nil {
		log.Warn("stream info rpc: live read failed", zap.String("broadcaster_id", req.BroadcasterID), zap.Error(err))
		return projectorrpc.StreamInfoReply{BroadcasterID: req.BroadcasterID, Error: "live read failed"}
	}
	return projectorrpc.StreamInfoReply{BroadcasterID: req.BroadcasterID, Live: state.Live, Known: state.Known}
}
