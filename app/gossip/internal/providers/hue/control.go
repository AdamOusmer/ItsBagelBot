// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue

import (
	"context"
	"net/http"
	"regexp"
	"slices"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"

	"golang.org/x/sync/errgroup"
)

// Device ids come from channel settings and go into the request path, so only bridge ids pass.
var resourceID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

var resourceKinds = map[string]string{kindLight: kindLight, kindRoom: kindGroup, kindZone: kindGroup}

func resourcePath(light gossiprpc.Light) (string, error) {
	kind := resourceKinds[light.SKU]
	if kind == "" || !resourceID.MatchString(light.Device) {
		return "", &core.UpstreamError{Status: http.StatusNotFound, Message: "unknown light"}
	}
	return kind + "/" + light.Device, nil
}

func sceneID(scene gossiprpc.LightScene) string {
	var id string
	if codec.Unmarshal(scene.Value, &id) != nil || !resourceID.MatchString(id) {
		return ""
	}
	return id
}

func validScene(scene gossiprpc.LightScene) bool {
	return scene.Type == kindScene && scene.Instance == sceneInstance && sceneID(scene) != ""
}

func (s session) Drive(ctx context.Context, light gossiprpc.Light, req gossiprpc.Request) error {
	err := s.drive(ctx, light, req)
	if err != nil {
		s.api.warn(ctx, "hue control failed", s.broadcaster, err)
	}
	return err
}

func (s session) drive(ctx context.Context, light gossiprpc.Light, req gossiprpc.Request) error {
	if req.Scene != nil {
		_, err := s.put(ctx, kindScene+"/"+sceneID(*req.Scene), recallOf(req))
		return err
	}
	path, err := resourcePath(light)
	if err != nil {
		return err
	}
	offline, err := s.put(ctx, path, lookOf(req))
	if err != nil {
		return err
	}
	if offline && light.SKU == kindLight {
		return &core.UpstreamError{Status: http.StatusServiceUnavailable, Message: "light is offline"}
	}
	return nil
}

type lightState struct {
	ID   string     `json:"id"`
	Look lightLooks `json:"look"`
}

func (s session) Snapshot(ctx context.Context, light gossiprpc.Light) codec.RawMessage {
	states, err := s.readStates(ctx, light)
	if err != nil {
		s.api.warn(ctx, "hue state read failed", s.broadcaster, err)
	}
	raw, _ := codec.Marshal(states)
	return raw
}

func (s session) readStates(ctx context.Context, light gossiprpc.Light) ([]lightState, error) {
	path, err := resourcePath(light)
	if err != nil {
		return nil, err
	}
	members := []string{light.Device}
	if light.SKU != kindLight {
		path = kindLight
		members, err = s.members(ctx, light.Device)
	}
	if err != nil {
		return nil, err
	}
	lights, err := readAll[lightResource](ctx, s, path)
	if err != nil {
		return nil, err
	}
	var states []lightState
	for _, found := range lights {
		if slices.Contains(members, found.ID) {
			states = append(states, lightState{ID: found.ID, Look: found.look()})
		}
	}
	return states, nil
}

func (s session) members(ctx context.Context, device string) ([]string, error) {
	found, err := s.readHome(ctx, false)
	return found.Groups[device].Lights, err
}

func (s session) Restore(ctx context.Context, _ gossiprpc.Light, raw codec.RawMessage) (bool, error) {
	var states []lightState
	if err := codec.Unmarshal(raw, &states); err != nil {
		return false, err
	}
	var g errgroup.Group
	for _, state := range states {
		g.Go(func() error {
			_, err := s.put(ctx, kindLight+"/"+state.ID, state.Look)
			return err
		})
	}
	return len(states) > 0, g.Wait()
}
