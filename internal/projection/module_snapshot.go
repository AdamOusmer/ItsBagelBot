// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"reflect"
	"sync"
	"time"

	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/cache"
)

// Views and plans derived from them are shared across events and must remain immutable.
type ModuleSnapshot struct {
	Views map[string]ModuleView
	plans sync.Map
}

func DeriveModules[T any](snapshot *ModuleSnapshot, build func(map[string]ModuleView) T) T {
	if snapshot == nil {
		return build(nil)
	}
	key := reflect.TypeFor[T]()
	if get, found := snapshot.plans.Load(key); found {
		return get.(func() T)()
	}
	get, _ := snapshot.plans.LoadOrStore(key, sync.OnceValue(func() T { return build(snapshot.Views) }))
	return get.(func() T)()
}

func moduleSnapshotBytes(snapshot *ModuleSnapshot) int64 {
	const cacheAndMapOverhead, moduleSlotBytes, planEstimate = 256, 128, 1536
	size := int64(cacheAndMapOverhead + planEstimate)
	for name, view := range snapshot.Views {
		size += int64(moduleSlotBytes + len(name) + cap(view.Configs))
	}
	return size
}

func (s *ModuleSnapshot) views() map[string]ModuleView {
	if s == nil {
		return nil
	}
	return s.Views
}

func (c *Client) moduleSnapshot(ctx context.Context, id uint64) (*ModuleSnapshot, error) {
	return c.modules.GetOrLoad(ctx, id, func(ctx context.Context) (*ModuleSnapshot, error) {
		return c.readModules(ctx, id)
	})
}

func (c *Client) readModules(ctx context.Context, id uint64) (*ModuleSnapshot, error) {
	views, projected, err := c.store.GetModules(ctx, id)
	if err == nil && projected {
		loadSource(ctx, "projection.modules.source", "valkey")
		return &ModuleSnapshot{Views: views}, nil
	}
	return c.modulesRPC(ctx, id)
}

type moduleAttempt struct {
	snapshot *ModuleSnapshot
	failure  error
}

func (c *Client) modulesRPC(ctx context.Context, id uint64) (*ModuleSnapshot, error) {
	if outage, down := c.moduleOutages.Get(id); down {
		loadSource(ctx, "projection.modules.source", "rpc_backoff")
		return nil, outage.failure
	}
	attempt, err := c.moduleOutages.GetOrLoadTTL(ctx, id, func(ctx context.Context) (moduleAttempt, time.Duration, error) {
		reply, err := bus.RequestJSONTimeout[modulesReply](ctx, c.nc, c.subjects.Modules, projectionRequest(id), c.rpcTimeout)
		if err == nil {
			loadSource(ctx, "projection.modules.source", "rpc")
			return moduleAttempt{snapshot: &ModuleSnapshot{Views: ModuleMap(reply.Modules)}}, cache.SkipStoreTTL, nil
		}
		loadSource(ctx, "projection.modules.source", "rpc_error")
		if ctx.Err() != nil {
			return moduleAttempt{}, 0, err
		}
		return moduleAttempt{failure: err}, moduleOutageBackoff, nil
	})
	if err != nil {
		return nil, err
	}
	return attempt.snapshot, attempt.failure
}
