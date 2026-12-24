// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"slices"
	"strings"

	"ItsBagelBot/pkg/catalog"
)

type Section string

const (
	SectionCommands      Section = "commands"
	SectionModules       Section = "modules"
	SectionChannelpoints Section = "channelpoints"
	SectionBilling       Section = "billing"
)

var GrantableSections = []Section{SectionCommands, SectionModules, SectionChannelpoints, SectionBilling}

type DashboardSection struct {
	ID        string
	LabelKey  string
	Href      string
	Match     []string
	OwnerOnly bool
	Beta      bool
}

var DashboardSections = []DashboardSection{
	{ID: "overview", LabelKey: "nav.overview", Href: "/", Match: []string{"/"}, OwnerOnly: true},
	{ID: "commands", LabelKey: "nav.commands", Href: "/commands", Match: []string{"/commands"}},
	{ID: "flows", LabelKey: "nav.flows", Href: "/flows", Match: []string{"/flows"}, OwnerOnly: true, Beta: true},
	{ID: "modules", LabelKey: "nav.modules", Href: "/modules", Match: []string{"/modules", "/counters", "/quotes", "/govee", "/channelpoints", "/timers", "/loyalty", "/giveaways", "/playqueue"}},
	{ID: "songqueue", LabelKey: "nav.songqueue", Href: "/songqueue", Match: []string{"/songqueue"}},
	{ID: "voice", LabelKey: "nav.voice", Href: "/voice", Match: []string{"/voice"}, OwnerOnly: true, Beta: true},
	{ID: "overlays", LabelKey: "nav.overlays", Href: "/overlays/hub", Match: []string{"/overlays"}, OwnerOnly: true, Beta: true},
	{ID: "billing", LabelKey: "nav.billing", Href: "/billing", Match: []string{"/billing"}},
	{ID: "settings", LabelKey: "nav.settings", Href: "/settings", Match: []string{"/settings", "/access"}, OwnerOnly: true},
}

var moduleCategoryLabel = map[string]string{
	"Chat": "modules.catChat", "Channel": "modules.catChannel", "Points": "modules.catPoints", "Play": "modules.catPlay",
	"Gear": "modules.catGear", "Moderation": "modules.catModeration", "Stats": "modules.catStats",
}

type NavChild struct {
	Href  string `json:"href"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

const slugAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

func categorySlug(name string) string {
	var out strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if strings.ContainsRune(slugAlphabet, r) {
			out.WriteRune(r)
			dash = false
		} else if !dash {
			out.WriteRune('-')
			dash = true
		}
	}
	return strings.Trim(out.String(), "-")
}

func ModuleSectionLinks(translate func(key string) string) []NavChild {
	order := catalog.CategoryOrder()
	counts := make(map[string]int, len(order))
	for _, def := range catalog.Modules() {
		if def.Indexable() {
			counts[def.Category]++
		}
	}
	links := make([]NavChild, 0, len(order))
	for _, name := range order {
		links = append(links, NavChild{Href: "/modules#cat-" + categorySlug(name), Label: translate(moduleCategoryLabel[name]), Count: counts[name]})
	}
	return links
}

func DelegatesTo(def catalog.ModuleDef, sections []string) bool {
	return slices.ContainsFunc(def.Delegates(), func(s string) bool { return slices.Contains(sections, s) })
}

func DelegateAllowedPaths(sections []string) []string {
	var allowed []string
	for _, section := range slices.DeleteFunc(slices.Clone(sections), func(s string) bool { return !slices.Contains(GrantableSections, Section(s)) }) {
		allowed = append(allowed, "/"+section)
	}
	for _, def := range catalog.Modules() {
		if def.Href != "" && DelegatesTo(def, sections) {
			allowed = append(allowed, def.Href)
		}
	}
	if slices.Contains(sections, string(SectionCommands)) {
		allowed = append(allowed, "/counters/list")
	}
	return allowed
}

func PathnameAllowed(pathname string, allowed, sections []string) bool {
	if slices.Contains(allowed, pathname) {
		return true
	}
	index := slices.IndexFunc(allowed, func(p string) bool { return strings.HasPrefix(pathname, p+"/") })
	if index < 0 {
		return false
	}
	prefix := allowed[index]
	if prefix != "/modules" {
		return true
	}
	id, _, _ := strings.Cut(pathname[len(prefix)+1:], "/")
	def, ok := catalog.Module(id)
	return !ok || DelegatesTo(def, sections)
}
