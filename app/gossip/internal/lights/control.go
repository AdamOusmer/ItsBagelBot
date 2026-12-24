// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	"context"
	"strings"
	"sync"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/provider"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/ratelimit"
)

const (
	maxControlLights  = 32
	rateWindowSeconds = 60.0
)

type Session interface {
	Drive(ctx context.Context, light gossiprpc.Light, req gossiprpc.Request) error
	Snapshot(ctx context.Context, light gossiprpc.Light) codec.RawMessage
	Restore(ctx context.Context, light gossiprpc.Light, snapshot codec.RawMessage) (restored bool, err error)
}

type Brand struct {
	Name             string
	ChangesPerMinute float64
	Open             func(ctx context.Context, broadcaster string) (Session, string)
	ValidScene       func(gossiprpc.LightScene) bool
	Explain          func(gossiprpc.Request, error) string
}

type Controller struct {
	brand      Brand
	cache      *core.Cache
	limiter    *ratelimit.Limiter
	buckets    core.Buckets
	retryAfter time.Duration
}

func NewController(brand Brand, d provider.Deps) *Controller {
	return &Controller{
		brand:      brand,
		cache:      d.Cache,
		limiter:    d.Limiter,
		buckets:    core.NewBuckets("ratelimit:gossip:"+brand.Name, brand.ChangesPerMinute, rateWindowSeconds),
		retryAfter: time.Duration(rateWindowSeconds / brand.ChangesPerMinute * float64(time.Second)),
	}
}

func (c *Controller) Control(ctx context.Context, req gossiprpc.Request) any {
	if msg := c.validateControl(req); msg != "" {
		return gossiprpc.LightControlReply{Error: msg}
	}
	broadcaster := strings.TrimSpace(req.ChannelID)
	session, msg := c.brand.Open(ctx, broadcaster)
	if msg != "" {
		return gossiprpc.LightControlReply{Error: msg}
	}
	if err := c.admit(ctx, broadcaster); err != nil {
		return gossiprpc.LightControlReply{Error: c.brand.Explain(req, err)}
	}
	if err := c.drive(ctx, session, req); err != nil {
		return gossiprpc.LightControlReply{Error: c.brand.Explain(req, err)}
	}
	return gossiprpc.LightControlReply{OK: true, SceneApplied: req.Scene != nil}
}

func (c *Controller) admit(ctx context.Context, broadcaster string) error {
	return c.buckets.WithKey("ratelimit:gossip:"+c.brand.Name+":"+broadcaster).Enforce(ctx, c.limiter, true)
}

// One light failing must not refund a redemption that changed the others.
func (c *Controller) drive(ctx context.Context, session Session, req gossiprpc.Request) error {
	targets := requestedLights(req)
	if req.HoldS > 0 {
		targets = distinctLights(targets)
	}
	errs := make([]error, len(targets))
	var wg sync.WaitGroup
	for i, light := range targets {
		wg.Go(func() { errs[i] = c.driveHeld(ctx, session, light, req) })
	}
	wg.Wait()
	var failure error
	for _, err := range errs {
		if err == nil {
			return nil
		}
		failure = err
	}
	return failure
}

func (c *Controller) driveHeld(ctx context.Context, session Session, light gossiprpc.Light, req gossiprpc.Request) error {
	if err := c.stageHold(ctx, session, light, req); err != nil {
		return err
	}
	return session.Drive(ctx, light, req)
}

func requestedLights(req gossiprpc.Request) []gossiprpc.Light {
	requested := req.Lights
	if len(requested) == 0 {
		requested = []gossiprpc.Light{{Device: req.Device, SKU: req.SKU}}
	}
	out := make([]gossiprpc.Light, len(requested))
	for i, light := range requested {
		out[i] = gossiprpc.Light{Device: strings.TrimSpace(light.Device), SKU: strings.TrimSpace(light.SKU)}
	}
	return out
}

func distinctLights(lights []gossiprpc.Light) []gossiprpc.Light {
	seen := make(map[string]struct{}, len(lights))
	out := make([]gossiprpc.Light, 0, len(lights))
	for _, light := range lights {
		if _, ok := seen[light.Device]; ok {
			continue
		}
		seen[light.Device] = struct{}{}
		out = append(out, light)
	}
	return out
}
