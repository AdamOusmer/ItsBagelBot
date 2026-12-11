// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import "slices"

type FeaturePreset string

const (
	PresetStartNew  FeaturePreset = "start-new"
	PresetIntegrate FeaturePreset = "integrate"
	PresetQuiet     FeaturePreset = "quiet"
	PresetImport    FeaturePreset = "import"
	PresetSongs     FeaturePreset = "songs"
)

type FeatureRow struct {
	Name    string
	Enabled bool
}

type FeatureChange struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

type featureChoice struct {
	name    string
	shipped bool
	enabled bool
}

func moduleOffered(preset FeaturePreset, def ModuleDef) bool {
	return preset != PresetIntegrate && def.Toggleable() && !def.Hidden
}

func moduleTarget(preset FeaturePreset, def ModuleDef) bool {
	if preset == PresetStartNew {
		return def.DefaultEnabled
	}
	return preset == PresetSongs && def.ID == ModSongqueue
}

func commandOffered(preset FeaturePreset, def BuiltinCommand) bool {
	return preset != PresetIntegrate || def.ID != "clip"
}

func commandTarget(preset FeaturePreset, def BuiltinCommand) bool {
	return preset == PresetStartNew && def.DefaultActive
}

func collectChoices[T any](defs []T, offered func(T) (featureChoice, bool)) []featureChoice {
	var out []featureChoice
	for _, def := range defs {
		if choice, ok := offered(def); ok {
			out = append(out, choice)
		}
	}
	return out
}

func presetChoices(preset FeaturePreset, picked []string) []featureChoice {
	modules := collectChoices(moduleCatalog, func(def ModuleDef) (featureChoice, bool) {
		isPicked := slices.Contains(picked, def.ID)
		return featureChoice{def.ID, def.DefaultEnabled, isPicked || moduleTarget(preset, def)}, isPicked || moduleOffered(preset, def)
	})
	commands := collectChoices(builtinCommands, func(def BuiltinCommand) (featureChoice, bool) {
		return featureChoice{def.ID, def.DefaultActive, commandTarget(preset, def)}, commandOffered(preset, def)
	})
	return append(modules, commands...)
}

func FeaturePresetChanges(preset FeaturePreset, rows []FeatureRow, picked ...string) []FeatureChange {
	if preset == PresetImport {
		return []FeatureChange{}
	}
	current := make(map[string]bool, len(rows))
	for _, row := range rows {
		current[row.Name] = row.Enabled
	}
	changes := []FeatureChange{}
	for _, choice := range presetChoices(preset, picked) {
		if choice.changes(current) {
			changes = append(changes, FeatureChange{Name: choice.name, Enabled: choice.enabled})
		}
	}
	return changes
}

func (c featureChoice) changes(current map[string]bool) bool {
	state, ok := current[c.name]
	if !ok {
		state = c.shipped
	}
	return state != c.enabled
}

var gatedBuiltins = []string{"followage", "accountage", "uptime", "title", "game"}

func ModuleFlags(rows []FeatureRow) map[string]bool {
	byName := make(map[string]bool, len(rows))
	for _, row := range rows {
		byName[row.Name] = row.Enabled
	}
	flags := make(map[string]bool, len(moduleCatalog)+len(gatedBuiltins))
	for _, def := range moduleCatalog {
		if !def.Toggleable() {
			continue
		}
		enabled, ok := byName[def.ID]
		flags[def.ID] = enabled || (!ok && def.DefaultEnabled)
	}
	for _, id := range gatedBuiltins {
		enabled, ok := byName[id]
		flags[id] = enabled || !ok
	}
	return flags
}

func WithBetaLocks(flags map[string]bool, premium bool) map[string]bool {
	out := make(map[string]bool, len(flags))
	for id, on := range flags {
		out[id] = on
	}
	for _, def := range moduleCatalog {
		if def.BetaLocked(premium) {
			out[def.ID] = false
		}
	}
	return out
}
