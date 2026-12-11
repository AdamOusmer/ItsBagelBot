// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package bus

import (
	"context"
	"time"

	"github.com/nats-io/nats.go"
)

const coreFlushTimeout = 2 * time.Second

func PublishCoreFlushed(ctx context.Context, nc *nats.Conn, subject string, payload []byte) error {
	if err := PublishCore(ctx, nc, subject, payload); err != nil {
		return err
	}
	return nc.FlushTimeout(coreFlushTimeout)
}
