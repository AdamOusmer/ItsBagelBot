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
		overlays + ".overlay.delete":       rt.deleteOverlay,
		overlays + ".overlay.list":         rt.listOverlays,
		overlays + ".overlay.get":          rt.getOverlay,
		overlays + ".overlay.save":         rt.saveOverlay,
		overlays + ".overlay.rotate":       rt.rotateOverlay,
		overlays + ".overlay.add_template": rt.addTemplate,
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
		{id: 3, template: "mcsr", name: "MCSR Ranked", slug: "mcsr", field: "widget", revision: 1, value: object{"kind": "mcsr", "settings": object{}}},
		{id: 2, template: "songqueue", name: "Song requests", slug: "songs", field: "songs", revision: 1,
			value: object{"style": "glass", "up_next": true}},
		{id: 4, template: "pet", name: "Stream pet", slug: "pet", field: "widget", revision: 1, value: object{"kind": "pet", "settings": object{}}},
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
	return nil
}

func (rt *runtime) systemByID(id int) *systemOverlay {
	return rt.systemFor(func(s *systemOverlay) bool { return s.id == id })
}

func (rt *runtime) nextOverlayID() int {
	rt.overlaySequence++
	return overlayIDBase + rt.overlaySequence
}

func (rt *runtime) deleteOverlay(body object) any {
	id := number(body, "id")
	rt.systems = slices.DeleteFunc(rt.systems, func(s *systemOverlay) bool { return s.id == id })
	return object{}
}

func (rt *runtime) addTemplate(body object) any {
	template := text(body, "template")
	if body["instance"] == true {
		return rt.createSystem(body)
	}
	existing := rt.systemFor(func(s *systemOverlay) bool { return s.template == template })
	if existing != nil {
		return existing.view()
	}
	return rt.createSystem(body)
}

func (rt *runtime) createSystem(body object) any {
	template := text(body, "template")
	for _, fresh := range seedSystems() {
		if fresh.template != template {
			continue
		}
		fresh.id = rt.nextOverlayID()
		fresh.slug = fmt.Sprintf("%s-%d", template, fresh.id)
		style := text(body, "style")
		if template == "mcsr" && style != "" {
			fresh.value["settings"] = object{"layout": style}
		} else if style != "" {
			fresh.value["style"] = style
		}
		rt.systems = append(rt.systems, fresh)
		view := fresh.view()
		view["url"] = systemLink(fresh.slug, 0)
		return view
	}
	return refusal("invalid", "unknown overlay")
}

func (rt *runtime) listOverlays(object) any {
	views := make([]object, 0, len(rt.systems))
	for _, system := range rt.systems {
		view := system.view()
		view[system.field] = system.value
		views = append(views, view)
	}
	return object{"overlays": views}
}

func (rt *runtime) getOverlay(body object) any {
	id := number(body, "id")
	system := rt.systemByID(id)
	if system == nil {
		return refusal("not_found", "missing overlay")
	}
	return system.view()
}

func (rt *runtime) saveOverlay(body object) any {
	id := number(body, "id")
	system := rt.systemByID(id)
	if system == nil {
		return refusal("not_found", "missing overlay")
	}
	if number(body, "revision") != system.revision {
		return refusal("conflict", "revision changed")
	}
	if value, ok := body[system.field].(map[string]any); ok {
		system.value = value
		system.revision++
	}
	return system.view()
}

func (rt *runtime) rotateOverlay(body object) any {
	rt.rotations++
	id := number(body, "id")
	system := rt.systemByID(id)
	if system == nil {
		return refusal("not_found", "missing overlay")
	}
	system.revision++
	view := system.view()
	view["url"] = systemLink(system.slug, rt.rotations)
	return view
}
