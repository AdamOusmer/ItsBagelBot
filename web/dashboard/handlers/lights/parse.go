// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/handlers/channelpoints"
	"ItsBagelBot/web/dashboard/services"
)

func parseRewardDraft(form forms.Form) (services.RewardDraft, string) {
	core, message := channelpoints.ParseRewardCore(form.Text)
	if message != "" {
		return services.RewardDraft{}, message
	}
	return services.RewardDraft{RewardCore: core, AllowOff: form.Checked("allow_off"), AllowOffline: form.Checked("allow_offline")}, ""
}

func parseRewardForm(form forms.Form) (gossiprpc.LightDevice, services.RewardDraft, string) {
	device := gossiprpc.LightDevice{
		Device: importer.TrimJS(form.Text("device")), SKU: importer.TrimJS(form.Text("sku")),
		Name: importer.TrimJS(form.Text("deviceName")), Color: true,
	}
	if device.Device == "" || device.SKU == "" {
		return device, services.RewardDraft{}, "Pick a light first."
	}
	draft, message := parseRewardDraft(form)
	return device, draft, message
}

func validGroupName(name string) bool {
	return name != "" && importer.UTF16Len(name) <= services.LightGroupNameMax
}

func parseGroupInput(form forms.Form) (services.LightGroupInput, bool) {
	name := importer.TrimJS(form.Text("name"))
	lights, valid := services.ParseGroupLights(form.Text("lights"))
	if !valid || !validGroupName(name) {
		return services.LightGroupInput{}, false
	}
	return services.LightGroupInput{RewardID: importer.TrimJS(form.Text("reward_id")), Name: name, Lights: lights}, true
}
