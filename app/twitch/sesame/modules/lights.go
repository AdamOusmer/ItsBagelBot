// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"context"
	"errors"
	"slices"
	"strings"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	catalog "ItsBagelBot/internal/domain/analytics"
	"ItsBagelBot/internal/domain/i18n"
	"ItsBagelBot/internal/domain/outgress"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/bus"
	"ItsBagelBot/pkg/codec"

	"go.uber.org/zap"
)

// Never add a key or token here: this blob is projected and cached in cleartext.
type lightsConfig struct {
	RewardID     string            `json:"rewardId"`
	Device       string            `json:"device"`
	SKU          string            `json:"sku"`
	Lights       []gossiprpc.Light `json:"lights"`
	OnRedeem     string            `json:"onRedeem"`
	AllowOffline bool              `json:"allowOffline"`
	AllowOff     bool              `json:"allowOff"`
	ReplyMessage string            `json:"replyMessage"`
}

type lightsConfigs struct {
	Bindings []lightsConfig `json:"bindings"`
	Groups   []lightsConfig `json:"groups"`
}

func bindingsOf(c *module.Context) []lightsConfig {
	var wrap lightsConfigs
	_ = c.Decode(&wrap)
	if all := slices.Concat(wrap.Bindings, wrap.Groups); len(all) > 0 {
		return all
	}
	var single lightsConfig
	_ = c.Decode(&single)
	if lightsConfigured(single) {
		return []lightsConfig{single}
	}
	return nil
}

type lightsBrand string

const (
	goveeLights lightsBrand = "govee"
	hueLights   lightsBrand = "hue"
)

func Govee(d engine.Deps) module.Module { return goveeLights.module(d) }

func Hue(d engine.Deps) module.Module { return hueLights.module(d) }

func (b lightsBrand) module(d engine.Deps) module.Module {
	m := module.FromCatalog(string(b))
	m.On(engine.RedemptionAddType, b.redemption(d))
	return m.Build()
}

func (b lightsBrand) redemption(d engine.Deps) module.EventHandler {
	return func(ctx context.Context, c *module.Context, emit module.Emit) error {
		if d.Gossip == nil || d.Live == nil {
			return nil
		}
		cfg, ev, ok := decodeLightsRedemption(c)
		if !ok {
			return nil
		}
		ev.Claim(c)
		r := lightsRun{brand: b, d: d, emit: emit, ev: ev, cfg: cfg, locale: c.Locale, identity: engine.EventIdentity(&c.Env)}
		if !r.livePermits(ctx, c.BroadcasterID) {
			r.refund("govee.refund.offline")
			return nil
		}
		r.apply(ctx)
		return nil
	}
}

type lightsRun struct {
	brand    lightsBrand
	d        engine.Deps
	emit     module.Emit
	ev       engine.RedemptionEvent
	cfg      lightsConfig
	locale   string
	identity string
}

func (r lightsRun) apply(ctx context.Context) {
	req, label, ok := lightsIntent(r.cfg, strings.TrimSpace(r.ev.UserInput))
	if !ok {
		r.refund("govee.refund.colour")
		return
	}
	if err := r.control(ctx, req); err != nil {
		r.refund(lightsFailureKey(err))
		return
	}
	r.chat(r.reply(label))
	r.d.Analytics.AddContext(ctx, catalog.RewardsRedeems, 1, string(r.brand), "ok")
	emitRedemptionStatus(r.emit, r.ev, defaultFulfillStatus(r.cfg.OnRedeem))
}

func (r lightsRun) control(ctx context.Context, req gossiprpc.Request) error {
	req.ChannelID = r.ev.BroadcasterUserID
	req.Device = r.cfg.Device
	req.SKU = r.cfg.SKU
	req.Lights = r.cfg.Lights
	var reply gossiprpc.LightControlReply
	return r.d.Dedup.Effect(ctx, engine.EffectRef{Identity: r.identity, Effect: string(r.brand) + ":control"}, func(ctx context.Context) error {
		return r.d.Gossip.Call(ctx, engine.GossipRoute{Provider: string(r.brand), Endpoint: "control"}, req, &reply)
	})
}

func lightsIntent(cfg lightsConfig, input string) (gossiprpc.Request, string, bool) {
	if cfg.AllowOff && isOffInput(input) {
		return gossiprpc.Request{PowerOff: true}, "off", true
	}
	rgb, ok := parseColor(input)
	if !ok {
		return gossiprpc.Request{}, "", false
	}
	return gossiprpc.Request{ColorRGB: rgb}, input, true
}

func isOffInput(input string) bool {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "off", "turn off", "lights off", "light off":
		return true
	default:
		return false
	}
}

var lightsReplyTokens = []module.SpecEntry{
	{Name: "user", Doc: "the redeemer's display name"},
	{Name: "input", Doc: "the text the redeemer typed, sanitized (see sanitizeRewardInput)"},
	{Name: "color", Doc: "the resolved colour name"},
}

func (r lightsRun) reply(color string) string {
	text := r.cfg.ReplyMessage
	if strings.TrimSpace(text) == "" {
		text = "@{user} set the lights to {color}!"
	}
	return r.render(r.brand, text, color)
}

func (r lightsRun) render(namespace lightsBrand, text, color string) string {
	user := strings.TrimPrefix(displayName(r.ev.UserName, r.ev.UserLogin), "@")
	return module.KV(
		"user", user,
		"color", color,
		"input", sanitizeRewardInput(r.ev.UserInput),
	).WithLocale(module.Locale(r.locale)).WithNamespace(module.Namespace(namespace)).ExpandString(text)
}

func decodeLightsRedemption(c *module.Context) (lightsConfig, engine.RedemptionEvent, bool) {
	bindings := bindingsOf(c)
	if len(bindings) == 0 || len(c.Env.Event) == 0 {
		return lightsConfig{}, engine.RedemptionEvent{}, false
	}
	var ev engine.RedemptionEvent
	if err := codec.Unmarshal(c.Env.Event, &ev); err != nil {
		return lightsConfig{}, ev, false
	}
	if ev.BroadcasterUserID == "" {
		return lightsConfig{}, ev, false
	}
	for _, b := range bindings {
		if lightsConfigured(b) && b.RewardID == ev.Reward.ID {
			return b, ev, true
		}
	}
	return lightsConfig{}, ev, false
}

func lightsConfigured(cfg lightsConfig) bool {
	if cfg.RewardID == "" {
		return false
	}
	if len(cfg.Lights) > 0 {
		return true
	}
	return cfg.Device != "" && cfg.SKU != ""
}

func (r lightsRun) livePermits(ctx context.Context, broadcasterID uint64) bool {
	if r.cfg.AllowOffline {
		return true
	}
	live, err := r.d.Live.IsLive(ctx, broadcasterID)
	if err != nil {
		if r.d.Log != nil {
			r.d.Log.Warn("lights: live check failed, refunding", module.BIDField(broadcasterID), zap.String("brand", string(r.brand)), zap.Error(err))
		}
		return false
	}
	return live
}

var lightsFailureKeys = map[string]string{
	gossiprpc.GoveeNoKey:   "govee.refund.setup",
	gossiprpc.HueNoAccount: "govee.refund.setup",
	gossiprpc.HueReconnect: "govee.refund.setup",
	gossiprpc.LightsBusy:   "govee.refund.busy",
}

func lightsFailureKey(err error) string {
	var re bus.RPCReplyError
	if errors.As(err, &re) {
		if key, ok := lightsFailureKeys[re.Message]; ok {
			return key
		}
	}
	return "govee.refund.unreachable"
}

// The refund lines are shared by every brand and written with the govee: tokens.
func (r lightsRun) refund(key string) {
	r.d.Analytics.Count(catalog.RewardsRedeems, string(r.brand), lightsRedeemResults[key])
	r.chat(r.render(goveeLights, i18n.T(r.locale, key), ""))
	emitRedemptionStatus(r.emit, r.ev, outgress.RedemptionCanceled)
}

var lightsRedeemResults = map[string]string{
	"govee.refund.offline":     "offline",
	"govee.refund.colour":      "bad_input",
	"govee.refund.setup":       "setup",
	"govee.refund.busy":        "busy",
	"govee.refund.unreachable": "unreachable",
}

func (r lightsRun) chat(text string) {
	r.emit(&module.Output{
		Type:          outgress.TypeChat,
		BroadcasterID: r.ev.BroadcasterUserID,
		Text:          text,
	})
}

func defaultFulfillStatus(onRedeem string) string {
	switch onRedeem {
	case onRedeemCancel:
		return outgress.RedemptionCanceled
	case onRedeemLeave:
		return ""
	default:
		return outgress.RedemptionFulfilled
	}
}

func emitRedemptionStatus(emit module.Emit, ev engine.RedemptionEvent, status string) {
	if status != "" {
		emit(ev.Resolve(status))
	}
}
