// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"time"

	transactionsrpc "ItsBagelBot/internal/domain/rpc/transactions"

	"ItsBagelBot/web/dashboard/platform/rpc"
)

const donationsTimeout = 5 * time.Second

func (s *Services) DonationsSummary(ctx context.Context, actorID string, days int) (transactionsrpc.DonationsReply, error) {
	return rpc.Request[transactionsrpc.DonationsReply](ctx, s.RPC, rpc.Call{
		Subject: transactionsrpc.DonationsSubject,
		Body:    transactionsrpc.DonationsRequest{ActorID: actorID, Days: days},
		Timeout: donationsTimeout,
	})
}
