// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"
	"strconv"

	"github.com/nats-io/nats.go"

	projectionrpc "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/bus"
)

type userReader struct {
	nc      *nats.Conn
	store   *projection.Store
	subject string
}

func (r userReader) user(ctx context.Context, id uint64) (projection.User, error) {
	u, found, err := r.store.GetUserRuntime(ctx, id)
	if found || err != nil {
		return u, err
	}
	return r.fetch(ctx, id)
}

func (r userReader) fetch(ctx context.Context, id uint64) (projection.User, error) {
	reply, err := bus.RequestJSONTimeout[projectionrpc.UserReply](ctx, r.nc, r.subject,
		projectionrpc.Request{UserID: strconv.FormatUint(id, 10)}, poweredOwnerTimeout)
	if bus.NotFoundReply(err) {
		return projection.User{}, nil
	}
	if err != nil {
		return projection.User{}, err
	}
	if err := r.store.SetUser(ctx, id, projection.UserFromReply(reply)); err != nil {
		return projection.User{}, err
	}
	u, _, err := r.store.GetUserRuntime(ctx, id)
	return u, err
}
