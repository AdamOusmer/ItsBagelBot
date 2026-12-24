// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	"strings"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

func (c *Controller) validateControl(req gossiprpc.Request) string {
	if msg := validateTargets(req); msg != "" {
		return msg
	}
	if req.Brightness < 0 || req.Brightness > 100 {
		return "brightness out of range"
	}
	if kelvinOutOfRange(req.Kelvin) {
		return "colour temperature out of range"
	}
	if msg := validateHold(req); msg != "" {
		return msg
	}
	return c.validateLook(req)
}

func kelvinOutOfRange(kelvin int) bool {
	return kelvin != 0 && !inKelvinRange(kelvin)
}

func inKelvinRange(kelvin int) bool {
	return kelvin >= 2000 && kelvin <= 9000
}

func validateTargets(req gossiprpc.Request) string {
	if strings.TrimSpace(req.ChannelID) == "" {
		return "missing channel"
	}
	targets := requestedLights(req)
	if len(targets) > maxControlLights {
		return "too many lights"
	}
	for _, light := range targets {
		if light.Device == "" || light.SKU == "" {
			return "missing device"
		}
	}
	return ""
}

func validateHold(req gossiprpc.Request) string {
	if req.HoldS < 0 || req.HoldS > 60 {
		return "hold out of range"
	}
	if req.HoldS > 0 && strings.TrimSpace(req.HoldID) == "" {
		return "missing hold id"
	}
	return ""
}

func (c *Controller) validateLook(req gossiprpc.Request) string {
	if req.PowerOff {
		return validatePowerOff(req)
	}
	if multipleLooks(req) {
		return "pick one look"
	}
	if req.Scene != nil {
		return c.validateScene(*req.Scene)
	}
	if usesColorRGB(req) && !validColorRGB(req.ColorRGB) {
		return "colour out of range"
	}
	return ""
}

func (c *Controller) validateScene(scene gossiprpc.LightScene) string {
	if !c.brand.ValidScene(scene) {
		return "invalid scene"
	}
	return ""
}

func multipleLooks(req gossiprpc.Request) bool {
	if req.Scene != nil {
		return req.Kelvin > 0 || req.KeepLook
	}
	return req.Kelvin > 0 && req.KeepLook
}

func usesColorRGB(req gossiprpc.Request) bool {
	return req.Kelvin == 0 && !req.KeepLook
}

func validatePowerOff(req gossiprpc.Request) string {
	if req.Scene != nil {
		return "scene cannot be combined with power off"
	}
	if asksForLook(req) {
		return "power off cannot be combined with a look"
	}
	return ""
}

func asksForLook(req gossiprpc.Request) bool {
	return req.Kelvin > 0 || req.KeepLook || req.Brightness > 0
}

func validColorRGB(rgb int) bool {
	return rgb >= 0 && rgb <= 0xFFFFFF
}
