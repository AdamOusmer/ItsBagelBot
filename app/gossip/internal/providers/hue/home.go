// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package hue

import (
	"context"
	"slices"
	"time"

	"ItsBagelBot/app/gossip/internal/core"
	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	"ItsBagelBot/pkg/codec"

	"golang.org/x/sync/errgroup"
)

const (
	homeTTL     = 60 * time.Second
	negativeTTL = 10 * time.Second

	kindLight = "light"
	kindRoom  = "room"
	kindZone  = "zone"
	kindScene = "scene"
	kindGroup = "grouped_light"

	sceneInstance = "recall"
)

type reference struct {
	RID   string `json:"rid"`
	RType string `json:"rtype"`
}

type metadata struct {
	Name string `json:"name"`
}

type lightResource struct {
	ID               string       `json:"id"`
	Owner            reference    `json:"owner"`
	Metadata         metadata     `json:"metadata"`
	On               *onState     `json:"on"`
	Dimming          *dimming     `json:"dimming"`
	Color            *colorState  `json:"color"`
	ColorTemperature *temperature `json:"color_temperature"`
}

type groupResource struct {
	ID       string      `json:"id"`
	Metadata metadata    `json:"metadata"`
	Children []reference `json:"children"`
	Services []reference `json:"services"`
}

type sceneResource struct {
	ID       string    `json:"id"`
	Metadata metadata  `json:"metadata"`
	Group    reference `json:"group"`
}

type lightGroup struct {
	Owner  string   `json:"owner"`
	Lights []string `json:"lights"`
}

type home struct {
	Devices []gossiprpc.LightDevice `json:"devices"`
	Groups  map[string]lightGroup   `json:"groups"`
}

func (s session) readHome(ctx context.Context, fresh bool) (home, error) {
	key := s.connection.key("home")
	if fresh {
		if err := s.api.cache.DelJSON(ctx, key); err != nil {
			return home{}, err
		}
	}
	return core.Cached(ctx, s.api.cache, key, homeTTL, negativeTTL, nil, s.fetchHome)
}

func (s session) fetchHome(ctx context.Context) (home, error) {
	var lights []lightResource
	var rooms, zones []groupResource
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) { lights, err = readAll[lightResource](ctx, s, kindLight); return err })
	g.Go(func() (err error) { rooms, err = readAll[groupResource](ctx, s, kindRoom); return err })
	g.Go(func() (err error) { zones, err = readAll[groupResource](ctx, s, kindZone); return err })
	if err := g.Wait(); err != nil {
		return home{}, err
	}
	out := home{Devices: []gossiprpc.LightDevice{}, Groups: map[string]lightGroup{}}
	out.addGroups(kindRoom, rooms, lights)
	out.addGroups(kindZone, zones, lights)
	for _, light := range lights {
		device := gossiprpc.LightDevice{Device: light.ID, SKU: kindLight, Name: light.Metadata.Name}
		light.addAbilities(&device)
		out.Devices = append(out.Devices, device)
	}
	return out, nil
}

func (h *home) addGroups(kind string, groups []groupResource, lights []lightResource) {
	for _, group := range groups {
		id, members := group.controlID(), group.members(lights)
		if id == "" || len(members) == 0 {
			continue
		}
		device := gossiprpc.LightDevice{Device: id, SKU: kind, Name: group.Metadata.Name}
		held := lightGroup{Owner: group.ID}
		for _, light := range members {
			light.addAbilities(&device)
			held.Lights = append(held.Lights, light.ID)
		}
		h.Devices = append(h.Devices, device)
		h.Groups[id] = held
	}
}

func (g groupResource) members(lights []lightResource) []lightResource {
	return slices.DeleteFunc(slices.Clone(lights), func(light lightResource) bool { return !g.holds(light) })
}

func (g groupResource) controlID() string {
	for _, service := range g.Services {
		if service.RType == kindGroup {
			return service.RID
		}
	}
	return ""
}

func (g groupResource) holds(light lightResource) bool {
	return slices.ContainsFunc(g.Children, func(child reference) bool {
		return child.RID == light.ID || child.RID == light.Owner.RID
	})
}

func (l lightResource) addAbilities(device *gossiprpc.LightDevice) {
	device.Power = true
	device.Brightness = device.Brightness || l.Dimming != nil
	device.Color = device.Color || l.Color != nil
	if l.ColorTemperature == nil {
		return
	}
	coolest, warmest := l.ColorTemperature.Schema.bounds()
	device.KelvinMax = max(device.KelvinMax, kelvinOf(coolest))
	if low := kelvinOf(warmest); device.KelvinMin == 0 || low < device.KelvinMin {
		device.KelvinMin = low
	}
}

func (s session) scenesFor(ctx context.Context, device string) ([]gossiprpc.LightScene, error) {
	found, err := s.readHome(ctx, false)
	if err != nil {
		return nil, err
	}
	out := []gossiprpc.LightScene{}
	group, ok := found.Groups[device]
	if !ok {
		return out, nil
	}
	key := s.connection.key("scenes")
	scenes, err := core.Cached(ctx, s.api.cache, key, homeTTL, negativeTTL, nil, func(ctx context.Context) ([]sceneResource, error) {
		return readAll[sceneResource](ctx, s, kindScene)
	})
	if err != nil {
		return nil, err
	}
	for _, scene := range scenes {
		if scene.Group.RID == group.Owner {
			out = append(out, scene.option())
		}
	}
	return out, nil
}

func (r sceneResource) option() gossiprpc.LightScene {
	return gossiprpc.LightScene{ID: r.ID, Name: r.Metadata.Name, Type: kindScene, Instance: sceneInstance, Value: codec.RawMessage(`"` + r.ID + `"`)}
}
