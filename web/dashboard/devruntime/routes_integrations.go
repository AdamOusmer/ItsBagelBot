//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"
)

func (rt *runtime) integrationRoutes() map[string]route {
	govee, hue, spotify, gossip, outgress := rt.sub.GoveeKey, rt.sub.HueKey, rt.sub.SpotifyKey, rt.sub.Gossip, rt.sub.OutgressRPC
	return map[string]route{
		hue + ".status":           func(object) any { return object{"present": rt.keys["hue"]} },
		hue + ".clear":            rt.setKey("hue", false),
		gossip + ".hue.devices":   rt.lightDevices("hue", hueDevices()),
		gossip + ".hue.scenes":    hueScenes,
		govee + ".status":         func(object) any { return object{"present": rt.keys["govee"]} },
		govee + ".set":            rt.setKey("govee", true),
		govee + ".clear":          rt.setKey("govee", false),
		gossip + ".govee.devices": rt.lightDevices("govee", goveeDevices()),
		gossip + ".govee.scenes":  rt.goveeScenes,
		spotify + ".status": func(object) any {
			return object{"present": rt.keys["spotify"], "scopes": rt.cfg.SpotifyScopes, "needs_reconnect": false}
		},
		spotify + ".clear":              rt.setKey("spotify", false),
		spotify + ".app.status":         rt.spotifyAppStatus,
		spotify + ".app.set":            rt.spotifyAppSet,
		spotify + ".app.clear":          rt.setKey("spotifyApp", false),
		gossip + ".spotify.playerqueue": func(object) any { return object{"error": "unavailable"} },
		gossip + ".spotify.search":      func(object) any { return object{"tracks": demoTracks()} },
		gossip + ".spotify.artist": func(body object) any {
			return object{"artist": object{"id": text(body, "artist_id"), "name": "The Proofers"}}
		},
		outgress + ".channelpoints.create": rt.rewardReply,
		outgress + ".channelpoints.update": rt.rewardReply,
		outgress + ".channelpoints.list":   rt.listRewards,
		rt.sub.Automations + ".run": func(object) any {
			return object{"accepted": true, "run_id": "demo-run-" + strconv.FormatInt(time.Now().UnixMilli(), 10)}
		},
		gossip + ".custom.fetch": func(object) any { return fetchTestRun() },
	}
}

func (rt *runtime) setKey(name string, present bool) route {
	return func(object) any {
		rt.keys[name] = present
		return object{"ok": true}
	}
}

func (rt *runtime) lightDevices(brand string, devices []object) route {
	return func(object) any {
		if !rt.keys[brand] {
			return object{"key_rejected": true}
		}
		return object{"devices": devices}
	}
}

func hueScenes(body object) any {
	if text(body, "sku") == "light" {
		return object{"scenes": []object{}}
	}
	scenes := []object{}
	for index, name := range []string{"Relax", "Savanna sunset", "Tokyo"} {
		id := fmt.Sprintf("0de50000-0000-4000-8000-00000000010%d", index)
		scenes = append(scenes, object{"id": id, "name": name, "type": "scene", "instance": "recall", "value": id})
	}
	return object{"scenes": scenes}
}

func (rt *runtime) goveeScenes(body object) any {
	if text(body, "device") != goveeDevices()[0]["device"] {
		return object{"scenes": []object{}}
	}
	scenes := []object{}
	for index, name := range []string{"Sunset glow", "Aurora", "Party"} {
		id := 101 + index
		scenes = append(scenes, object{"id": fmt.Sprintf("lightScene:%d", id), "name": name, "type": "devices.capabilities.dynamic_scene", "instance": "lightScene", "value": id})
	}
	return object{"scenes": scenes}
}

func (rt *runtime) listRewards(object) any {
	return object{"rewards": []object{{"id": "hydrate", "title": "Hydrate", "cost": 100, "is_enabled": true}, {"id": "song", "title": "Song request", "cost": 500, "is_enabled": true}}}
}

func (rt *runtime) spotifyAppStatus(object) any {
	if !rt.keys["spotifyApp"] {
		return object{"present": false, "client_id": ""}
	}
	return object{"present": true, "client_id": rt.spotifyClient}
}

func (rt *runtime) spotifyAppSet(body object) any {
	rt.keys["spotifyApp"] = true
	rt.spotifyClient = text(body, "client_id")
	return object{"ok": true}
}

func (rt *runtime) rewardReply(body object) any {
	reward := object{}
	if given, ok := body["reward"].(map[string]any); ok {
		maps.Copy(reward, given)
	}
	if strings.EqualFold(text(reward, "title"), "noscope") {
		return object{"missing_scope": true}
	}
	id := text(body, "reward_id")
	if id == "" {
		id = text(reward, "id")
	}
	if id == "" {
		rt.rewardCount++
		id = fmt.Sprintf("demo-reward-%d", rt.rewardCount)
	}
	reward["id"] = id
	return object{"reward": reward}
}
