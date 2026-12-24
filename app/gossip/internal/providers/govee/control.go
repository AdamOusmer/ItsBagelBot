// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package govee

import (
	"context"
	"errors"
	"net/http"

	"ItsBagelBot/app/gossip/internal/core"
	"ItsBagelBot/app/gossip/internal/lights"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type controlRequest struct {
	RequestID string         `json:"requestId"`
	Payload   controlPayload `json:"payload"`
}

type controlPayload struct {
	SKU        string            `json:"sku"`
	Device     string            `json:"device"`
	Capability controlCapability `json:"capability"`
}

type controlCapability struct {
	Type     string `json:"type"`
	Instance string `json:"instance"`
	Value    any    `json:"value"`
}

type controlResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Msg     string `json:"msg"`
}

type session struct {
	http        *core.HTTPClient
	log         *zap.Logger
	headers     map[string]string
	broadcaster string
}

func (p *api) openSession(ctx context.Context, broadcaster string) (lights.Session, string) {
	key, msg := p.controlKey(ctx, broadcaster)
	if msg != "" {
		return nil, msg
	}
	return session{http: p.http, log: p.log, headers: authHeader(key), broadcaster: broadcaster}, ""
}

func (s session) Drive(ctx context.Context, light gossiprpc.Light, req gossiprpc.Request) error {
	for _, step := range controlSteps(req) {
		if err := s.set(ctx, light, step); err != nil {
			monitor.TxnLogger(ctx, s.log).Warn("govee control step failed",
				zap.String("broadcaster", s.broadcaster), zap.String("sku", light.SKU), zap.String("device", light.Device),
				zap.String("capability", step.capType), zap.String("instance", step.instance), zap.Any("value", step.value), zap.Error(err))
			return err
		}
	}
	return nil
}

func (s session) set(ctx context.Context, light gossiprpc.Light, step controlStep) error {
	body, err := codec.Marshal(controlRequest{
		RequestID: uuid.NewString(),
		Payload: controlPayload{
			SKU:        light.SKU,
			Device:     light.Device,
			Capability: controlCapability{Type: step.capType, Instance: step.instance, Value: step.value},
		},
	})
	if err != nil {
		return err
	}
	var resp controlResponse
	req := core.Request{Method: http.MethodPost, Path: controlPath, Headers: s.headers, Body: body}
	if err := s.http.Do(ctx, req, &resp); err != nil {
		return err
	}
	return goveeCodeError(resp.Code, resp.Message+resp.Msg)
}

func validScene(scene gossiprpc.LightScene) bool {
	if !sceneCapabilityAllowed(scene.Type, scene.Instance) {
		return false
	}
	_, _, ok := parseSceneValue(scene.Instance, scene.Value)
	return ok
}

type controlStep struct {
	capType  string
	instance string
	value    any
}

func controlSteps(req gossiprpc.Request) []controlStep {
	if req.PowerOff {
		return []controlStep{{powerCapabilityType, powerInstance, 0}}
	}
	steps := []controlStep{{powerCapabilityType, powerInstance, 1}}
	switch {
	case req.Scene != nil:
		value, _, _ := parseSceneValue(req.Scene.Instance, req.Scene.Value)
		steps = append(steps, controlStep{req.Scene.Type, req.Scene.Instance, value})
	case req.Kelvin > 0:
		steps = append(steps, controlStep{colorCapabilityType, kelvinInstance, req.Kelvin})
	case !req.KeepLook:
		steps = append(steps, controlStep{colorCapabilityType, colorInstance, req.ColorRGB})
	}
	if req.Brightness > 0 {
		steps = append(steps, controlStep{brightnessCapabilityType, brightnessInstance, req.Brightness})
	}
	return steps
}

func (p *api) controlKey(ctx context.Context, broadcaster string) (key, msg string) {
	key, err := p.resolveKey(ctx, broadcaster)
	if err != nil {
		p.log.Warn("govee key resolve failed", zap.String("broadcaster", broadcaster), zap.Error(err))
		return "", "could not read your Govee key"
	}
	if key == "" {
		return "", gossiprpc.GoveeNoKey
	}
	return key, ""
}

func goveeCodeError(code int, message string) error {
	if code != 0 && code != 200 {
		return &core.UpstreamError{Status: code, Message: message}
	}
	return nil
}

func authHeader(key string) map[string]string {
	return map[string]string{apiKeyHeader: key}
}

func explainControl(req gossiprpc.Request, err error) string {
	if req.Scene != nil && sceneKindUnsupported(err) {
		return "this light does not have that scene"
	}
	var ue *core.UpstreamError
	if !errors.As(err, &ue) {
		return "could not reach your lights"
	}
	switch ue.Status {
	case http.StatusTooManyRequests:
		return gossiprpc.LightsBusy
	case http.StatusBadRequest:
		return rejectedCommand(ue.Message)
	}
	return "could not reach your lights"
}

func rejectedCommand(reason string) string {
	if reason == "" {
		return "Govee rejected this command for your light"
	}
	return "Govee rejected this command for your light: " + reason
}
