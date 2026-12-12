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

// An alias inherits UnmarshalJSON, which prevents Inertia from encoding the embedded row.
type commandRow contract.CommandView

type commandView struct {
	commandRow
	Builtin bool `json:"builtin,omitempty"`
	Premium bool `json:"premium,omitempty"`
}

func parsePerm(raw string, fallback string) string {
	if slices.Contains(catalog.Perms(), catalog.Perm(raw)) {
		return raw
	}
	return fallback
}

func builtinResponse(def catalog.BuiltinCommand, fields map[string]any) string {
	if !def.Editable {
		return def.Summary
	}
	if def.ReplyKey == "" {
		return def.Preview
	}
	reply, _ := fields[def.ReplyKey].(string)
	return cmp.Or(reply, def.Preview)
}

func builtinView(def catalog.BuiltinCommand, row *contract.ModuleView) commandView {
	var fields map[string]any
	active := def.DefaultActive
	if row != nil {
		active = row.IsEnabled
		if err := json.Unmarshal(row.Configs, &fields); err != nil {
			fields = nil
		}
	}
	permission, _ := fields["permission"].(string)
	return commandView{
		commandRow: commandRow{
			Name: def.ID, Aliases: def.Aliases, Response: builtinResponse(def, fields), IsActive: active,
			Perm: parsePerm(permission, string(def.DefaultPerm)), Cooldown: uint(def.DefaultCooldown),
			StreamOnlineOnly: def.LiveOnly,
		},
		Builtin: true, Premium: def.Premium,
	}
}

func visibleBuiltins(custom []contract.CommandView, modules []contract.ModuleView) ([]commandView, map[string]bool) {
	byName := make(map[string]*contract.ModuleView, len(modules))
	for i := range modules {
		byName[modules[i].Name] = &modules[i]
	}
	defs := catalog.BuiltinCommands()
	merged := make([]commandView, 0, len(defs)+len(custom))
	remaining := make(map[string]bool, len(custom))
	for _, c := range custom {
		remaining[c.Name] = true
	}
	for _, def := range defs {
		view := builtinView(def, byName[def.ID])
		yield := def.Yields && !view.IsActive
		if yield && remaining[def.ID] {
			continue
		}
		delete(remaining, def.ID)
		merged = append(merged, view)
	}
	return merged, remaining
}

func mergeCommands(custom []contract.CommandView, modules []contract.ModuleView) []commandView {
	merged, remaining := visibleBuiltins(custom, modules)
	for _, c := range custom {
		if remaining[c.Name] {
			merged = append(merged, commandView{commandRow: commandRow(c)})
		}
	}
	return merged
}
