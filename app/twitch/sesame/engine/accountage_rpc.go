// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"context"
	"time"

	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/pkg/cache"

	"github.com/nats-io/nats.go"
)

const (
	accountAgeRPCTimeout  = 3500 * time.Millisecond
	accountAgePositiveTTL = time.Hour
	accountAgeNegativeTTL = time.Minute
)

type AccountAgeResult struct {
	TargetID  string
	UserFound bool
	CreatedAt time.Time
}

type AccountAgeLookup interface {
	Lookup(ctx context.Context, targetID, targetLogin string) (AccountAgeResult, error)
}

// TwitchAccountLookup resolves current login ownership for point transfers.
// Age display caches must not send points to an account under an old login.
type TwitchAccountLookup interface {
	ResolveLogin(ctx context.Context, login string) (string, bool, error)
}

func (a *AccountAgeRPC) ResolveLogin(ctx context.Context, login string) (string, bool, error) {
	result, _, err := a.rpc.load(ctx, outgressrpc.AccountAgeRequest{TargetLogin: login})
	if err != nil {
		return "", false, err
	}
	return result.TargetID, result.UserFound, nil
}

type AccountAgeRPC struct {
	rpc *cachedRPC[outgressrpc.AccountAgeRequest, outgressrpc.AccountAgeReply, AccountAgeResult]
}

func NewAccountAgeRPC(nc *nats.Conn, prefix string) *AccountAgeRPC {
	return &AccountAgeRPC{rpc: newBusRPC[outgressrpc.AccountAgeRequest](nc, rpcEndpoint{
		subject:  rpcSubject(prefix, "accountage"),
		timeout:  accountAgeRPCTimeout,
		capacity: cache.DefaultCapacity,
		missTTL:  accountAgeNegativeTTL,
	}, decodeAccountAge)}
}

func decodeAccountAge(reply outgressrpc.AccountAgeReply) (AccountAgeResult, time.Duration, error) {
	result := AccountAgeResult{TargetID: reply.TargetID, UserFound: reply.UserFound, CreatedAt: reply.CreatedAt}
	return result, ttlWhen(result.UserFound, accountAgePositiveTTL, accountAgeNegativeTTL), lookupReplyError(reply.Error, reply.RetryAtUnixMilli)
}

func (a *AccountAgeRPC) Lookup(ctx context.Context, targetID, targetLogin string) (AccountAgeResult, error) {
	targetLogin = validate.NormalizeLogin(targetLogin)
	return a.rpc.lookup(ctx, targetCacheKey(targetID, targetLogin), outgressrpc.AccountAgeRequest{TargetID: targetID, TargetLogin: targetLogin})
}
