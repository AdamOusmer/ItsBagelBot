// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/lights"
	"ItsBagelBot/app/gossip/internal/provider"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/monitor"
	"ItsBagelBot/pkg/ratelimit"

	"go.uber.org/zap"
)

const (
	providerName      = "hue"
	defaultBaseURL    = "https://api.meethue.com"
	defaultRateLimit  = 10.0
	defaultDailyLimit = 50000.0
	dayWindowSeconds  = 86400.0

	httpTimeout     = 6 * time.Second
	lookupTimeout   = 8 * time.Second
	controlTimeout  = 12 * time.Second
	exchangeTimeout = 15 * time.Second

	unreachable = "could not reach your lights"
)

type Config struct {
	BaseURL      string
	ClientID     string
	ClientSecret string
	RateLimit    float64
	DailyLimit   float64
}

type api struct {
	cfg     Config
	http    *core.HTTPClient
	cache   *core.Cache
	keys    provider.HueCredResolver
	limiter *ratelimit.Limiter
	daily   core.Buckets
	log     *zap.Logger
}

func New(cfg Config, d provider.Deps) provider.Provider {
	b := provider.NewProvider(providerName, d).Trusted()
	cfg = cfg.withDefaults()
	p := &api{
		cfg:     cfg,
		http:    b.Client(cfg.BaseURL, nil, httpTimeout),
		cache:   d.Cache,
		keys:    d.HueKeys,
		limiter: d.Limiter,
		daily:   core.NewBuckets("ratelimit:gossip:hue:app", cfg.DailyLimit, dayWindowSeconds),
		log:     d.Logger(),
	}
	controller := lights.NewController(lights.Brand{
		Name: providerName, ChangesPerMinute: cfg.RateLimit,
		Open: p.openSession, ValidScene: validScene, Explain: explainControl,
	}, d)
	b.Endpoint("exchange").Timeout(exchangeTimeout).Handle(p.exchange)
	b.Endpoint("devices").Timeout(lookupTimeout).Handle(p.devices)
	b.Endpoint("scenes").Timeout(lookupTimeout).Handle(p.scenes)
	b.Endpoint("control").Timeout(controlTimeout).Handle(controller.Control)
	b.Endpoint("restore").Timeout(controlTimeout).Handle(controller.Restore)
	return b.Build()
}

func (cfg Config) withDefaults() Config {
	cfg.BaseURL = strings.TrimSuffix(cfg.BaseURL, "/")
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.RateLimit <= 0 {
		cfg.RateLimit = defaultRateLimit
	}
	if cfg.DailyLimit <= 0 {
		cfg.DailyLimit = defaultDailyLimit
	}
	return cfg
}

func (p *api) devices(ctx context.Context, req gossiprpc.Request) any {
	s, msg := p.open(ctx, strings.TrimSpace(req.ChannelID))
	if msg != "" {
		return refusedDevices(msg)
	}
	found, err := s.readHome(ctx, req.Fresh)
	if err != nil {
		p.warn(ctx, "hue lights fetch failed", s.broadcaster, err)
		return refusedDevices(explain(err))
	}
	return gossiprpc.LightDevicesReply{Devices: found.Devices}
}

func refusedDevices(msg string) gossiprpc.LightDevicesReply {
	return gossiprpc.LightDevicesReply{Error: msg, KeyRejected: msg == gossiprpc.HueReconnect}
}

func (p *api) scenes(ctx context.Context, req gossiprpc.Request) any {
	device := strings.TrimSpace(req.Device)
	if device == "" {
		return gossiprpc.LightScenesReply{Error: "missing device"}
	}
	s, msg := p.open(ctx, strings.TrimSpace(req.ChannelID))
	if msg != "" {
		return refusedScenes(msg)
	}
	scenes, err := s.scenesFor(ctx, device)
	if err != nil {
		p.warn(ctx, "hue scenes fetch failed", s.broadcaster, err)
		return refusedScenes(explain(err))
	}
	return gossiprpc.LightScenesReply{Scenes: scenes}
}

func refusedScenes(msg string) gossiprpc.LightScenesReply {
	return gossiprpc.LightScenesReply{Error: msg, KeyRejected: msg == gossiprpc.HueReconnect}
}

func explain(err error) string {
	var ue *core.UpstreamError
	if !errors.As(err, &ue) {
		return unreachable
	}
	switch ue.Status {
	case http.StatusTooManyRequests:
		return gossiprpc.LightsBusy
	case http.StatusForbidden:
		return gossiprpc.HueReconnect
	case http.StatusNotFound:
		return "this light or scene is no longer on your Hue bridge"
	case http.StatusBadRequest:
		return "Hue rejected this command for your light: " + ue.Message
	}
	return unreachable
}

func explainControl(_ gossiprpc.Request, err error) string { return explain(err) }

func (p *api) warn(ctx context.Context, what, broadcaster string, err error) {
	monitor.TxnLogger(ctx, p.log).Warn(what, zap.String("broadcaster", broadcaster), zap.Error(err))
}
