// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package govee

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/lights"
	"ItsBagelBot/app/gossip/internal/provider"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	devicesTTL  = 60 * time.Second
	scenesTTL   = 60 * time.Second
	negativeTTL = 10 * time.Second

	httpTimeout    = 6 * time.Second
	devicesTimeout = 8 * time.Second
	scenesTimeout  = 8 * time.Second
	controlTimeout = 12 * time.Second

	defaultRateLimit = 8.0

	apiKeyHeader = "Govee-API-Key"

	devicesPath = "/router/api/v1/user/devices"
	controlPath = "/router/api/v1/device/control"

	scenesPath    = "/router/api/v1/device/scenes"
	diyScenesPath = "/router/api/v1/device/diy-scenes"

	powerCapabilityType      = "devices.capabilities.on_off"
	powerInstance            = "powerSwitch"
	colorCapabilityType      = "devices.capabilities.color_setting"
	colorInstance            = "colorRgb"
	kelvinInstance           = "colorTemperatureK"
	brightnessCapabilityType = "devices.capabilities.range"
	brightnessInstance       = "brightness"

	dynamicSceneCapabilityType = "devices.capabilities.dynamic_scene"
	diySceneCapabilityType     = "devices.capabilities.diy_color_setting"
	lightSceneInstance         = "lightScene"
	diySceneInstance           = "diyScene"
	snapshotInstance           = "snapshot"
)

type Config struct {
	BaseURL   string
	RateLimit float64
}

const providerName = "govee"

type api struct {
	http  *core.HTTPClient
	cache *core.Cache
	keys  provider.BroadcasterKeyResolver
	log   *zap.Logger
}

func New(cfg Config, d provider.Deps) provider.Provider {
	b := provider.NewProvider(providerName, d).Trusted()
	p := newAPI(cfg, d, b)
	if cfg.RateLimit <= 0 {
		cfg.RateLimit = defaultRateLimit
	}
	controller := lights.NewController(lights.Brand{
		Name: providerName, ChangesPerMinute: cfg.RateLimit,
		Open: p.openSession, ValidScene: validScene, Explain: explainControl,
	}, d)
	b.Endpoint("devices").Timeout(devicesTimeout).Handle(p.devices)
	b.Endpoint("scenes").Timeout(scenesTimeout).Handle(p.scenes)
	b.Endpoint("control").Timeout(controlTimeout).Handle(controller.Control)
	b.Endpoint("restore").Timeout(controlTimeout).Handle(controller.Restore)
	return b.Build()
}

func newAPI(cfg Config, d provider.Deps, b *provider.Builder) *api {
	base := strings.TrimSuffix(cfg.BaseURL, "/")
	if base == "" {
		base = "https://openapi.api.govee.com"
	}
	return &api{
		http:  b.Client(base, nil, httpTimeout),
		cache: d.Cache,
		keys:  d.GoveeKeys,
		log:   d.Logger(),
	}
}

func (p *api) resolveKey(ctx context.Context, broadcasterID string) (string, error) {
	if strings.TrimSpace(broadcasterID) == "" {
		return "", nil
	}
	return p.keys.Key(ctx, broadcasterID)
}

type deviceListResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    []struct {
		SKU          string             `json:"sku"`
		Device       string             `json:"device"`
		DeviceName   string             `json:"deviceName"`
		Capabilities []deviceCapability `json:"capabilities"`
	} `json:"data"`
}

type capabilityID struct {
	Type     string `json:"type"`
	Instance string `json:"instance"`
}

type deviceCapability struct {
	capabilityID
	Parameters codec.RawMessage `json:"parameters"`
}

func cachedBytesFor(fresh bool) func(context.Context, *core.Cache, string, func(context.Context) error, func(context.Context) ([]byte, time.Duration, error)) ([]byte, error) {
	if fresh {
		return core.CachedBytesFresh
	}
	return core.CachedBytes
}

func (p *api) devices(ctx context.Context, req gossiprpc.Request) any {
	log := monitor.TxnLogger(ctx, p.log)
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.LightDevicesReply{Error: "missing channel"}
	}
	key, err := p.resolveKey(ctx, broadcaster)
	if err != nil {
		log.Warn("govee key resolve failed", zap.String("broadcaster", broadcaster), zap.Error(err))
		return gossiprpc.LightDevicesReply{Error: "could not read your Govee key"}
	}
	if key == "" {
		return gossiprpc.LightDevicesReply{Error: gossiprpc.GoveeNoKey}
	}

	cacheKey := core.Key(providerName, "devices", broadcaster)
	b, err := cachedBytesFor(req.Fresh)(ctx, p.cache, cacheKey, nil, func(ctx context.Context) ([]byte, time.Duration, error) {
		b, ttl, _, err := core.BuildReplyWithMapper(ctx, devicesTTL, negativeTTL,
			p.fetchDevices(key),
			func(msg string) any { return gossiprpc.LightDevicesReply{Error: msg} },
			devicesErrMapper,
		)
		return b, ttl, err
	})
	if err == nil {
		return codec.RawMessage(b)
	}
	log.Warn("govee devices fetch failed", zap.String("broadcaster", broadcaster), zap.Error(err))
	if keyRejected(err) {
		return gossiprpc.LightDevicesReply{Error: "Govee did not accept this API key", KeyRejected: true}
	}
	return gossiprpc.LightDevicesReply{Error: "device lookup failed"}
}

func keyRejected(err error) bool {
	var ue *core.UpstreamError
	return errors.As(err, &ue) && (ue.Status == http.StatusUnauthorized || ue.Status == http.StatusForbidden)
}

func devicesErrMapper(err error) (string, core.Pin) {
	if keyRejected(err) {
		return "", core.PinNone
	}
	return core.FriendlyUpstream(err)
}

func (p *api) fetchDevices(key string) func(context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		var resp deviceListResponse
		req := core.Request{Method: http.MethodGet, Path: devicesPath, Headers: authHeader(key)}
		if err := p.http.Do(ctx, req, &resp); err != nil {
			return nil, err
		}
		if err := goveeCodeError(resp.Code, resp.Message); err != nil {
			return nil, err
		}
		return buildDevicesReply(resp), nil
	}
}

func buildDevicesReply(resp deviceListResponse) gossiprpc.LightDevicesReply {
	out := gossiprpc.LightDevicesReply{Devices: make([]gossiprpc.LightDevice, 0, len(resp.Data))}
	for _, d := range resp.Data {
		device := gossiprpc.LightDevice{Device: d.Device, SKU: d.SKU, Name: d.DeviceName}
		for _, c := range d.Capabilities {
			applyDeviceCapability(&device, c)
		}
		out.Devices = append(out.Devices, device)
	}
	return out
}

func applyDeviceCapability(device *gossiprpc.LightDevice, c deviceCapability) {
	switch c.capabilityID {
	case capabilityID{powerCapabilityType, powerInstance}:
		device.Power = true
	case capabilityID{brightnessCapabilityType, brightnessInstance}:
		device.Brightness = true
	case capabilityID{colorCapabilityType, colorInstance}:
		device.Color = true
	case capabilityID{colorCapabilityType, kelvinInstance}:
		device.KelvinMin, device.KelvinMax = kelvinRange(c.Parameters)
	}
}

func kelvinRange(raw codec.RawMessage) (int, int) {
	var parameters struct {
		Range struct {
			Min int `json:"min"`
			Max int `json:"max"`
		} `json:"range"`
	}
	if err := codec.Unmarshal(raw, &parameters); err != nil {
		return 0, 0
	}
	return parameters.Range.Min, parameters.Range.Max
}

type sceneOption struct {
	Name  string           `json:"name"`
	Value codec.RawMessage `json:"value"`
}

type sceneCapability struct {
	Type       string `json:"type"`
	Instance   string `json:"instance"`
	Parameters struct {
		Options []sceneOption `json:"options"`
	} `json:"parameters"`
}

type deviceRequest struct {
	RequestID string        `json:"requestId"`
	Payload   devicePayload `json:"payload"`
}

type devicePayload struct {
	SKU    string `json:"sku"`
	Device string `json:"device"`
}

type sceneListResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Msg     string `json:"msg"`
	Payload struct {
		Capabilities []sceneCapability `json:"capabilities"`
	} `json:"payload"`
}

type sceneDeviceListResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    []struct {
		SKU          string            `json:"sku"`
		Device       string            `json:"device"`
		Capabilities []sceneCapability `json:"capabilities"`
	} `json:"data"`
}

type scenePair struct {
	ParamID int64 `json:"paramId"`
	ID      int64 `json:"id"`
}

func (p *api) scenes(ctx context.Context, req gossiprpc.Request) any {
	broadcaster := strings.TrimSpace(req.ChannelID)
	if broadcaster == "" {
		return gossiprpc.LightScenesReply{Error: "missing channel"}
	}
	target := devicePayload{SKU: strings.TrimSpace(req.SKU), Device: strings.TrimSpace(req.Device)}
	if target.SKU == "" || target.Device == "" {
		return gossiprpc.LightScenesReply{Error: "missing device"}
	}
	key, msg := p.controlKey(ctx, broadcaster)
	if msg != "" {
		return gossiprpc.LightScenesReply{Error: msg}
	}

	cacheKey := core.Key(providerName, "scenes", core.CacheID(broadcaster, target.SKU, target.Device))
	b, err := cachedBytesFor(req.Fresh)(ctx, p.cache, cacheKey, nil, func(ctx context.Context) ([]byte, time.Duration, error) {
		b, ttl, _, err := core.BuildReplyWithMapper(ctx, scenesTTL, negativeTTL,
			p.fetchScenes(key, target),
			func(msg string) any { return gossiprpc.LightScenesReply{Error: msg} },
			scenesErrMapper,
		)
		return b, ttl, err
	})
	if err == nil {
		return codec.RawMessage(b)
	}
	monitor.TxnLogger(ctx, p.log).Warn("govee scenes fetch failed", zap.String("broadcaster", broadcaster), zap.Error(err))
	if keyRejected(err) {
		return gossiprpc.LightScenesReply{Error: "Govee did not accept this API key", KeyRejected: true}
	}
	return gossiprpc.LightScenesReply{Error: "scene lookup failed"}
}

func scenesErrMapper(err error) (string, core.Pin) {
	var ue *core.UpstreamError
	if errors.As(err, &ue) && ue.Status == http.StatusTooManyRequests {
		return "Govee is rate limiting scene lookups, try again in a minute", core.PinThrottle
	}
	return "", core.PinNone
}

func (p *api) fetchScenes(key string, target devicePayload) func(context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		var dynamic, diy, listed []sceneCapability
		g, gctx := errgroup.WithContext(ctx)
		g.Go(func() (err error) {
			dynamic, err = p.fetchSceneList(gctx, key, scenesPath, target)
			return err
		})
		g.Go(func() (err error) {
			diy, err = p.fetchSceneList(gctx, key, diyScenesPath, target)
			return err
		})
		g.Go(func() (err error) {
			listed, err = p.fetchListedScenes(gctx, key, target)
			return err
		})
		if err := g.Wait(); err != nil {
			return nil, err
		}
		return buildScenesReply(dynamic, diy, listed), nil
	}
}

func (p *api) fetchSceneList(ctx context.Context, key, path string, target devicePayload) ([]sceneCapability, error) {
	body, err := codec.Marshal(deviceRequest{RequestID: uuid.NewString(), Payload: target})
	if err != nil {
		return nil, err
	}
	var resp sceneListResponse
	req := core.Request{Method: http.MethodPost, Path: path, Headers: authHeader(key), Body: body}
	err = p.http.Do(ctx, req, &resp)
	if err == nil {
		err = goveeCodeError(resp.Code, resp.Message+resp.Msg)
	}
	if sceneKindUnsupported(err) {
		return nil, nil
	}
	return resp.Payload.Capabilities, err
}

func (p *api) fetchListedScenes(ctx context.Context, key string, target devicePayload) ([]sceneCapability, error) {
	var resp sceneDeviceListResponse
	req := core.Request{Method: http.MethodGet, Path: devicesPath, Headers: authHeader(key)}
	if err := p.http.Do(ctx, req, &resp); err != nil {
		return nil, err
	}
	if err := goveeCodeError(resp.Code, resp.Message); err != nil {
		return nil, err
	}
	for _, d := range resp.Data {
		if d.SKU == target.SKU && d.Device == target.Device {
			return d.Capabilities, nil
		}
	}
	return nil, nil
}

func sceneKindUnsupported(err error) bool {
	var ue *core.UpstreamError
	return errors.As(err, &ue) && (ue.Status == http.StatusBadRequest || ue.Status == http.StatusNotFound)
}

func buildScenesReply(lists ...[]sceneCapability) gossiprpc.LightScenesReply {
	out := gossiprpc.LightScenesReply{Scenes: []gossiprpc.LightScene{}}
	seen := map[string]struct{}{}
	for _, list := range lists {
		for _, c := range list {
			if !sceneCapabilityAllowed(c.Type, c.Instance) {
				continue
			}
			out.Scenes = appendSceneOptions(out.Scenes, seen, c)
		}
	}
	return out
}

func appendSceneOptions(scenes []gossiprpc.LightScene, seen map[string]struct{}, c sceneCapability) []gossiprpc.LightScene {
	for _, o := range c.Parameters.Options {
		_, id, ok := parseSceneValue(c.Instance, o.Value)
		if !ok {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		scenes = append(scenes, gossiprpc.LightScene{ID: id, Name: o.Name, Type: c.Type, Instance: c.Instance, Value: o.Value})
	}
	return scenes
}

func sceneCapabilityAllowed(capType, instance string) bool {
	switch capType {
	case dynamicSceneCapabilityType:
		return instance == lightSceneInstance || instance == diySceneInstance || instance == snapshotInstance
	case diySceneCapabilityType:
		return instance == diySceneInstance
	}
	return false
}

func parseSceneValue(instance string, raw codec.RawMessage) (any, string, bool) {
	if value, id, ok := parseSceneNumber(instance, raw); ok {
		return value, id, true
	}
	return parseScenePair(instance, raw)
}

func nonNegative(values ...*int64) bool {
	for _, n := range values {
		if n == nil || *n < 0 {
			return false
		}
	}
	return true
}

func parseSceneNumber(instance string, raw codec.RawMessage) (any, string, bool) {
	var number *int64
	if err := codec.Unmarshal(raw, &number); err != nil || !nonNegative(number) {
		return nil, "", false
	}
	return *number, instance + ":" + strconv.FormatInt(*number, 10), true
}

func parseScenePair(instance string, raw codec.RawMessage) (any, string, bool) {
	var pair struct {
		ParamID *int64 `json:"paramId"`
		ID      *int64 `json:"id"`
	}
	if err := codec.Unmarshal(raw, &pair); err != nil || !nonNegative(pair.ParamID, pair.ID) {
		return nil, "", false
	}
	id := instance + ":" + strconv.FormatInt(*pair.ParamID, 10) + ":" + strconv.FormatInt(*pair.ID, 10)
	return scenePair{ParamID: *pair.ParamID, ID: *pair.ID}, id, true
}
