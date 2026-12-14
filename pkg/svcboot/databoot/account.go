// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package databoot

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/env/conf"

	"github.com/nats-io/nats.go"
)

func AccountInstance(nc *nats.Conn) func(context.Context, uint64) (int64, error) {
	return func(ctx context.Context, id uint64) (int64, error) {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		requested := strconv.FormatUint(id, 10)
		body, err := codec.Marshal(projection.Request{UserID: requested, FreshAccount: true})
		if err != nil {
			return 0, err
		}
		msg, err := bus.RequestWithContext(ctx, nc, conf.ProjectionUsersSubject.Get(), body)
		if err != nil {
			return 0, err
		}
		var reply projection.UserReply
		if err := codec.Unmarshal(msg.Data, &reply); err != nil {
			return 0, err
		}
		return canonicalAccountInstance(reply, requested)
	}
}

// Only canonical not-found proves absence; other refusals must not authorize account cleanup.
func canonicalAccountInstance(reply projection.UserReply, requested string) (int64, error) {
	if !reply.FreshAccount {
		return 0, errors.New("missing fresh account proof")
	}
	if reply.Code == domainrpc.CodeNotFound {
		if reply.UserID != requested || reply.AccountCreatedAt != 0 {
			return 0, errors.New("invalid canonical absence identity")
		}
		return 0, nil
	}
	if reply.Error != "" {
		return 0, errors.New(reply.Error)
	}
	if reply.Code != domainrpc.CodeOK {
		return 0, fmt.Errorf("canonical account refusal: %s", reply.Code)
	}
	if reply.UserID != requested || reply.AccountCreatedAt <= 0 {
		return 0, errors.New("invalid canonical account identity")
	}
	return reply.AccountCreatedAt, nil
}
