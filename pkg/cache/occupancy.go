// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package cache

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type OccupancySource interface {
	Len() int
	Capacity() int64
}

type byteOccupancy interface {
	estimatedBytes() (int64, bool)
}

func (c *Keyed[K, V]) estimatedBytes() (int64, bool) {
	if c.entryBytes == nil {
		return 0, false
	}
	return int64(c.client.EstimatedSize()), true
}

func appendOccupancy(fields []zap.Field, name string, c OccupancySource) []zap.Field {
	fields = append(fields, zap.Int(name+"_entries", c.Len()))
	var size int64
	var weighted bool
	if sized, ok := c.(byteOccupancy); ok {
		size, weighted = sized.estimatedBytes()
	}
	if !weighted {
		return append(fields, zap.Int64(name+"_capacity", c.Capacity()))
	}
	return append(fields, zap.Int64(name+"_estimated_bytes", size), zap.Int64(name+"_capacity_bytes", c.Capacity()))
}

func logOccupancy(log *zap.Logger, caches map[string]OccupancySource) {
	if log == nil || len(caches) == 0 {
		return
	}
	fields := make([]zap.Field, 0, len(caches)*2)
	for name, c := range caches {
		fields = appendOccupancy(fields, name, c)
	}
	log.Info("cache occupancy", fields...)
}

func StartOccupancyLogger(ctx context.Context, log *zap.Logger, interval time.Duration, caches map[string]OccupancySource) {
	if interval <= 0 {
		return
	}
	if log == nil || len(caches) == 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				logOccupancy(log, caches)
			}
		}
	}()
}
