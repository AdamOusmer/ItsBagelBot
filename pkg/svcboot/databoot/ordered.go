// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package databoot

import (
	"context"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/entutil"
	"go.uber.org/zap"
)

func Ordered[T any](log *zap.Logger, apply func(context.Context, string, []entutil.Delivery[T]) error) bus.OrderedHandler {
	return func(ctx context.Context, batch bus.OrderedBatch) error {
		deliveries := make([]entutil.Delivery[T], len(batch.Messages))
		for i, msg := range batch.Messages {
			d := &deliveries[i]
			d.StreamCreated = batch.StreamCreated
			d.StoredAt = msg.StoredAt()
			d.Sequence = msg.StreamSequence()
			d.MessageID = msg.UUID
			if err := codec.Unmarshal(msg.Payload, &d.Event); err != nil {
				log.Warn("invalid ordered event", zap.String("subject", batch.Subject), zap.Uint64("sequence", d.Sequence), zap.Error(err))
				d.Malformed = true
			}
		}
		return apply(ctx, batch.Subject, deliveries)
	}
}
