// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package analytics

import (
	"context"

	catalog "ItsBagelBot/internal/domain/analytics"

	recorder "ItsBagelBot/internal/analytics"
	modcatalog "ItsBagelBot/pkg/catalog"

	valkey_go "github.com/valkey-io/valkey-go"
	"go.uber.org/zap"
)

type Counters struct {
	recorder *recorder.Recorder
}

func New(client valkey_go.Client, log *zap.Logger) *Counters {
	defs := modcatalog.Modules()
	modules := make([]string, len(defs))
	for i, def := range defs {
		modules[i] = def.ID
	}
	registered := map[catalog.Kind][]string{catalog.KindModule: modules}
	return &Counters{recorder: recorder.New(client, log, registered, recorder.WithoutTicker())}
}

func (c *Counters) Count(metric string, dims ...string) {
	c.recorder.Count(catalog.Metric(metric), dims...)
}

func (c *Counters) Flush(ctx context.Context) error { return c.recorder.Flush(ctx) }
