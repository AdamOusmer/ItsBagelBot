// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package govee

import (
	"context"
	"net/http"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"

	"github.com/google/uuid"
)

const statePath = "/router/api/v1/device/state"

type lightState struct {
	Online     bool `json:"online"`
	Power      bool `json:"power"`
	Brightness int  `json:"brightness,omitempty"`
	ColorRGB   int  `json:"color_rgb,omitempty"`
	Kelvin     int  `json:"kelvin,omitempty"`
}

type stateCapability struct {
	capabilityID
	State struct {
		Value codec.RawMessage `json:"value"`
	} `json:"state"`
}

type stateResponse struct {
	controlResponse
	Payload struct {
		Capabilities []stateCapability `json:"capabilities"`
	} `json:"payload"`
}

func (s session) Snapshot(ctx context.Context, light gossiprpc.Light) codec.RawMessage {
	raw, _ := codec.Marshal(s.readState(ctx, light))
	return raw
}

func (s session) Restore(ctx context.Context, light gossiprpc.Light, raw codec.RawMessage) (bool, error) {
	var before lightState
	if err := codec.Unmarshal(raw, &before); err != nil {
		return false, err
	}
	if !before.Online {
		return false, nil
	}
	return true, s.Drive(ctx, light, gossiprpc.Request{
		PowerOff: !before.Power, Kelvin: before.Kelvin, ColorRGB: before.ColorRGB, Brightness: before.Brightness,
	})
}

func (s session) readState(ctx context.Context, light gossiprpc.Light) lightState {
	body, err := codec.Marshal(deviceRequest{RequestID: uuid.NewString(), Payload: devicePayload{SKU: light.SKU, Device: light.Device}})
	if err != nil {
		return lightState{}
	}
	var resp stateResponse
	req := core.Request{Method: http.MethodPost, Path: statePath, Headers: s.headers, Body: body}
	if err := s.http.Do(ctx, req, &resp); err != nil {
		return lightState{}
	}
	if goveeCodeError(resp.Code, resp.Message+resp.Msg) != nil {
		return lightState{}
	}
	var snapshot lightState
	for _, capability := range resp.Payload.Capabilities {
		capability.apply(&snapshot)
	}
	return snapshot
}

func (c stateCapability) apply(snapshot *lightState) {
	switch c.capabilityID {
	case capabilityID{"devices.capabilities.online", "online"}:
		snapshot.Online = stateValue[bool](c.State.Value)
	case capabilityID{powerCapabilityType, powerInstance}:
		snapshot.Power = stateValue[int](c.State.Value) == 1
	case capabilityID{brightnessCapabilityType, brightnessInstance}:
		snapshot.Brightness = stateValue[int](c.State.Value)
	case capabilityID{colorCapabilityType, colorInstance}:
		snapshot.ColorRGB = stateValue[int](c.State.Value)
	case capabilityID{colorCapabilityType, kelvinInstance}:
		snapshot.Kelvin = stateValue[int](c.State.Value)
	}
}

func stateValue[T int | bool](raw codec.RawMessage) T {
	var value T
	_ = codec.Unmarshal(raw, &value)
	return value
}
