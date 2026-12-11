//go:build dev

// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package devruntime

import (
	"fmt"
	"slices"
)

func (rt *runtime) overlayRoutes() map[string]route {
	overlays := rt.sub.Overlays
	return map[string]route{
		overlays + ".overlay.list":          rt.listOverlays,
		overlays + ".overlay.get":           rt.getOverlay,
		overlays + ".overlay.save":          rt.saveOverlay,
		overlays + ".overlay.rotate":        rt.rotateOverlay,
		overlays + ".overlay.add_template":  rt.addTemplate,
		overlays + ".overlay.create_custom": rt.createCustom,
		overlays + ".assets.list":           func(object) any { return object{"assets": rt.assets} },
		overlays + ".assets.delete":         rt.deleteAsset,
		overlays + ".feed.control":          rt.controlFeed,
	}
}

type systemOverlay struct {
	id       int
	template string
	name     string
	slug     string
	field    string
	value    object
	revision int
}

func seedSystems() []*systemOverlay {
	return []*systemOverlay{
		{id: 1, template: "powered", name: "Powered by Bagel", slug: "powered", field: "config", revision: 1,
			value: object{"every_minutes": 15, "show_seconds": 8, "directions": []string{"right"}, "align": "end"}},
		{id: 2, template: "songqueue", name: "Song requests", slug: "songs", field: "songs", revision: 1,
			value: object{"style": "glass", "up_next": true}},
	}
}

func (s *systemOverlay) view() object {
	return object{
		"id": s.id, "kind": "system", "template": s.template, "name": s.name, "revision": s.revision,
		"document": object{s.field: s.value},
	}
}

func (rt *runtime) systemFor(match func(*systemOverlay) bool) *systemOverlay {
	for _, system := range rt.systems {
		if match(system) {
			return system
		}
	}
	return rt.systems[0]
}

func (rt *runtime) systemByID(id int) *systemOverlay {
	return rt.systemFor(func(s *systemOverlay) bool { return s.id == id })
}

func (rt *runtime) addTemplate(body object) any {
	template := text(body, "template")
	return rt.systemFor(func(s *systemOverlay) bool { return s.template == template }).view()
}

func (rt *runtime) listOverlays(object) any {
	views := make([]object, 0, len(rt.systems)+len(rt.customs))
	for _, system := range rt.systems {
		views = append(views, system.view())
	}
	for _, custom := range rt.customs {
		views = append(views, object{"id": custom["id"], "kind": "custom", "name": custom["name"], "revision": custom["revision"]})
	}
	return object{"overlays": views}
}

func (rt *runtime) getOverlay(body object) any {
	id := number(body, "id")
	if custom, ok := rt.customs[id]; ok {
		return custom
	}
	return rt.systemByID(id).view()
}

func (rt *runtime) saveOverlay(body object) any {
	id := number(body, "id")
	if custom, ok := rt.customs[id]; ok {
		custom["document"] = body["document"]
		custom["revision"] = intOf(custom["revision"]) + 1
		return custom
	}
	system := rt.systemByID(id)
	if value, ok := body[system.field].(map[string]any); ok {
		system.value = value
		system.revision++
	}
	return system.view()
}

func (rt *runtime) rotateOverlay(body object) any {
	rt.rotations++
	system := rt.systemByID(number(body, "id"))
	system.revision++
	view := system.view()
	view["url"] = systemLink(system.slug, rt.rotations)
	return view
}

func (rt *runtime) createCustom(body object) any {
	id := customOverlayBase + len(rt.customs) + 1
	document, _ := body["document"].(map[string]any)
	custom := object{
		"id": id, "kind": "custom", "name": text(document, "name"), "revision": 1, "document": document,
		"url": fmt.Sprintf("https://overlay.itsbagelbot.com/o#demo-custom-%d", id),
	}
	rt.customs[id] = custom
	return custom
}

func (rt *runtime) deleteAsset(body object) any {
	id := text(body, "id")
	rt.assets = slices.DeleteFunc(rt.assets, func(row object) bool { return row["asset_id"] == id })
	return object{"ok": true}
}

type feedState struct {
	control, subathon object
	args              map[string]any
}

var feedActions = map[string]func(feedState){
	"pause":  func(s feedState) { s.control["paused"] = true },
	"resume": func(s feedState) { s.control["paused"] = false },
	"mute":   func(s feedState) { s.control["muted"] = true },
	"unmute": func(s feedState) { s.control["muted"] = false },
	"skip":   func(s feedState) { s.control["skip"] = intOf(s.control["skip"]) + 1 },
	"subathon_add": func(s feedState) {
		s.subathon["remaining_seconds"] = intOf(s.subathon["remaining_seconds"]) + number(s.args, "seconds")
	},
	"subathon_pause":  func(s feedState) { s.subathon["running"] = false },
	"subathon_resume": func(s feedState) { s.subathon["running"] = true },
	"subathon_reset":  func(s feedState) { s.subathon["running"], s.subathon["remaining_seconds"] = false, 0 },
}

func (rt *runtime) controlFeed(body object) any {
	state := feedState{}
	state.control, _ = rt.feed["control"].(object)
	state.subathon, _ = rt.feed["subathon"].(object)
	state.args, _ = body["args"].(map[string]any)
	if apply, ok := feedActions[text(body, "action")]; ok {
		apply(state)
	}
	return rt.feed
}
