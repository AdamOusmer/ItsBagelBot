// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
)

const holdGrace = 60 * time.Second

type holdLease struct {
	Owner    string           `json:"owner"`
	Snapshot codec.RawMessage `json:"snapshot"`
}

type heldLight struct {
	light    gossiprpc.Light
	lease    holdLease
	restored bool
	err      error
}

func (c *Controller) holdKey(broadcaster string, light gossiprpc.Light) string {
	return c.brand.Name + ":hold:" + broadcaster + ":" + light.Device
}

func (c *Controller) stageHold(ctx context.Context, session Session, light gossiprpc.Light, req gossiprpc.Request) error {
	key := c.holdKey(strings.TrimSpace(req.ChannelID), light)
	if req.HoldS == 0 {
		return c.cache.DelJSON(ctx, key)
	}
	var lease holdLease
	found, err := c.cache.GetJSON(ctx, key, &lease)
	if err != nil {
		return err
	}
	snapshot := session.Snapshot(ctx, light)
	if !found {
		lease.Snapshot = snapshot
	}
	lease.Owner = req.HoldID
	return c.cache.SetJSON(ctx, key, lease, time.Duration(req.HoldS)*time.Second+holdGrace)
}

func (c *Controller) Restore(ctx context.Context, req gossiprpc.Request) any {
	if msg := validateTargets(req); msg != "" {
		return gossiprpc.LightRestoreReply{Error: msg}
	}
	if strings.TrimSpace(req.HoldID) == "" {
		return gossiprpc.LightRestoreReply{Error: "missing hold id"}
	}
	broadcaster := strings.TrimSpace(req.ChannelID)
	held, err := c.findHolds(ctx, broadcaster, req)
	if err != nil {
		return c.restoreError(err)
	}
	if len(held) == 0 {
		return gossiprpc.LightRestoreReply{OK: true}
	}
	return c.applyRestore(ctx, broadcaster, held)
}

func (c *Controller) restoreError(err error) gossiprpc.LightRestoreReply {
	return gossiprpc.LightRestoreReply{Error: c.brand.Explain(gossiprpc.Request{}, err)}
}

func (c *Controller) findHolds(ctx context.Context, broadcaster string, req gossiprpc.Request) ([]heldLight, error) {
	var matches []heldLight
	for _, light := range distinctLights(requestedLights(req)) {
		var lease holdLease
		found, err := c.cache.GetJSON(ctx, c.holdKey(broadcaster, light), &lease)
		if err != nil {
			return nil, err
		}
		if found && lease.Owner == req.HoldID {
			matches = append(matches, heldLight{light: light, lease: lease})
		}
	}
	return matches, nil
}

func (c *Controller) applyRestore(ctx context.Context, broadcaster string, held []heldLight) gossiprpc.LightRestoreReply {
	session, msg := c.brand.Open(ctx, broadcaster)
	if msg != "" {
		return gossiprpc.LightRestoreReply{Error: msg}
	}
	if err := c.admit(ctx, broadcaster); err != nil {
		return c.restoreFailure(ctx, broadcaster, held, err)
	}
	if err := driveRestore(ctx, session, held); err != nil {
		return c.restoreFailure(ctx, broadcaster, held, err)
	}
	return c.finishRestore(ctx, broadcaster, held)
}

func driveRestore(ctx context.Context, session Session, held []heldLight) error {
	var wg sync.WaitGroup
	for i := range held {
		wg.Go(func() { held[i].restored, held[i].err = session.Restore(ctx, held[i].light, held[i].lease.Snapshot) })
	}
	wg.Wait()
	for _, light := range held {
		if rateLimited(light.err) {
			return light.err
		}
	}
	return nil
}

func rateLimited(err error) bool {
	var upstream *core.UpstreamError
	return errors.As(err, &upstream) && upstream.Status == http.StatusTooManyRequests
}

func (c *Controller) restoreFailure(ctx context.Context, broadcaster string, held []heldLight, err error) gossiprpc.LightRestoreReply {
	if !rateLimited(err) {
		return c.restoreError(err)
	}
	for _, light := range held {
		if err := c.cache.SetJSON(ctx, c.holdKey(broadcaster, light.light), light.lease, c.retryAfter+holdGrace); err != nil {
			return c.restoreError(err)
		}
	}
	return gossiprpc.LightRestoreReply{RateLimited: true, RetryAfterMS: c.retryAfter.Milliseconds()}
}

func (c *Controller) finishRestore(ctx context.Context, broadcaster string, held []heldLight) gossiprpc.LightRestoreReply {
	var restored int
	var failure error
	for _, light := range held {
		if light.err != nil {
			failure = errors.Join(failure, light.err)
			continue
		}
		if light.restored {
			restored++
		}
		failure = errors.Join(failure, c.cache.DelJSON(ctx, c.holdKey(broadcaster, light.light)))
	}
	if failure != nil {
		reply := c.restoreError(failure)
		reply.Restored = restored
		return reply
	}
	return gossiprpc.LightRestoreReply{OK: true, Restored: restored}
}
