// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package projection

import (
	"context"
	"time"

	"ItsBagelBot/internal/domain/automation"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	"ItsBagelBot/pkg/cache"
)

const automationsCacheCapacity int64 = 4096

type automationEntry struct {
	list  []automation.Automation
	index *automation.TriggerIndex
}

type automationLists = cache.Keyed[uint64, automationEntry]

func newAutomationCache(ttl time.Duration) *automationLists {
	return cache.NewKeyed[uint64, automationEntry](automationsCacheCapacity, ttl, cache.BoundedFreshness(), cache.StaleOnError(ttl))
}

func (c *Client) automationsSubject() string {
	if c.subjects.Automations != "" {
		return c.subjects.Automations
	}
	return automationrpc.ProjectionAutomationsSubj
}

// The returned slice is the cached one; callers must not mutate it.
func (c *Client) Automations(ctx context.Context, userID uint64) ([]automation.Automation, error) {
	entry, err := c.automationEntry(ctx, userID)
	return entry.list, err
}

// AutomationIndex returns the triggers compiled when the channel's list entered the cache.
func (c *Client) AutomationIndex(ctx context.Context, userID uint64) (*automation.TriggerIndex, error) {
	entry, err := c.automationEntry(ctx, userID)
	return entry.index, err
}

func (c *Client) automationEntry(ctx context.Context, userID uint64) (automationEntry, error) {
	return c.automations.GetOrLoad(ctx, userID, func(ctx context.Context) (automationEntry, error) {
		if list, projected, err := c.store.GetAutomations(ctx, userID); err == nil && projected {
			loadSource(ctx, "projection.automations.source", "valkey")
			return automationEntry{list: list, index: automation.CompileIndex(list)}, nil
		}
		list, err := FetchAutomations(ctx, c.nc, AutomationRequest{Subject: c.automationsSubject(), UserID: userID, Timeout: c.rpcTimeout})
		if err != nil {
			loadSource(ctx, "projection.automations.source", "rpc_error")
			return automationEntry{}, err
		}
		loadSource(ctx, "projection.automations.source", "rpc")
		return automationEntry{list: list, index: automation.CompileIndex(list)}, nil
	})
}
