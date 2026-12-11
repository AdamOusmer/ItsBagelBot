// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package commands

import (
	"cmp"
	"encoding/json"
	"slices"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
)

func ModuleRow(rows []contract.ModuleView, name string) *contract.ModuleView {
	at := slices.IndexFunc(rows, func(row contract.ModuleView) bool { return row.Name == name })
	if at < 0 {
		return nil
	}
	return &rows[at]
}

type commandRow contract.CommandView

type commandView struct {
	commandRow
	Builtin bool `json:"builtin,omitempty"`
	Premium bool `json:"premium,omitempty"`
}

func configString(configs json.RawMessage, key string) string {
	var fields map[string]any
	if json.Unmarshal(configs, &fields) != nil {
		return ""
	}
	text, _ := fields[key].(string)
	return text
}

func parsePerm(raw string, fallback string) string {
	if slices.Contains(catalog.Perms(), catalog.Perm(raw)) {
		return raw
	}
	return fallback
}

func builtinResponse(def catalog.BuiltinCommand, configs json.RawMessage) string {
	if !def.Editable {
		return def.Summary
	}
	if def.ReplyKey == "" {
		return def.Preview
	}
	return cmp.Or(configString(configs, def.ReplyKey), def.Preview)
}

func builtinView(def catalog.BuiltinCommand, row *contract.ModuleView) commandView {
	var configs json.RawMessage
	active := def.DefaultActive
	if row != nil {
		configs, active = row.Configs, row.IsEnabled
	}
	return commandView{
		commandRow: commandRow{
			Name: def.ID, Aliases: def.Aliases, Response: builtinResponse(def, configs), IsActive: active,
			Perm: parsePerm(configString(configs, "permission"), string(def.DefaultPerm)), Cooldown: uint(def.DefaultCooldown),
			StreamOnlineOnly: def.LiveOnly,
		},
		Builtin: true, Premium: def.Premium,
	}
}

func builtinViews(modules []contract.ModuleView) []commandView {
	byName := make(map[string]*contract.ModuleView, len(modules))
	for i := range modules {
		byName[modules[i].Name] = &modules[i]
	}
	defs := catalog.BuiltinCommands()
	views := make([]commandView, len(defs))
	for i, def := range defs {
		views[i] = builtinView(def, byName[def.ID])
	}
	return views
}

func yieldsTo(custom []contract.CommandView, view commandView) bool {
	def, ok := catalog.Builtin(view.Name)
	if !ok || !def.Yields {
		return false
	}
	return !view.IsActive && slices.ContainsFunc(custom, func(c contract.CommandView) bool { return c.Name == view.Name })
}

func keptBuiltins(custom []contract.CommandView, modules []contract.ModuleView) []commandView {
	kept := []commandView{}
	for _, view := range builtinViews(modules) {
		if !yieldsTo(custom, view) {
			kept = append(kept, view)
		}
	}
	return kept
}

func mergeCommands(custom []contract.CommandView, modules []contract.ModuleView) []commandView {
	merged := keptBuiltins(custom, modules)
	shown := make(map[string]bool, len(merged))
	for _, view := range merged {
		shown[view.Name] = true
	}
	for _, c := range custom {
		if !shown[c.Name] {
			merged = append(merged, commandView{commandRow: commandRow(c)})
		}
	}
	return merged
}
