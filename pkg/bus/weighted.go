// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"

	"bagel.local/policy/weighted"

	"github.com/newrelic/go-agent/v3/newrelic"

	"go.uber.org/zap"
)

type WeightedLane struct {
	Sub     Subscriber
	Subject string
	Handle  func(*Message) error
	Reserve int
}

type ScalePolicy = weighted.ScalePolicy

type Weighted = weighted.Consumer

// Handlers must be safe for concurrent use.
func ConsumeWeighted(ctx context.Context, app *newrelic.Application, lanes []WeightedLane, policy ScalePolicy, log *zap.Logger) (*Weighted, error) {
	spec := make([]weighted.Lane[*Message], len(lanes))
	for i, lane := range lanes {
		sub := lane.Sub
		subject := lane.Subject
		proc := newConsumeLane(app, subject, lane.Handle, log)
		spec[i] = weighted.Lane[*Message]{
			Subscribe: func(ctx context.Context) (<-chan *Message, error) {
				return sub.Subscribe(ctx, subject)
			},
			Process: proc.process,
			Nack:    func(message *Message) { message.Nack() },
			Reserve: lane.Reserve,
		}
	}
	return weighted.Start(ctx, spec, policy, log)
}
