// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import (
	"maps"
	"slices"
	"strings"
	"unicode"
)

const DisabledTriggersKey = "disabledTriggers"

type TriggerSet map[string]struct{}

type TriggerRow struct {
	Trigger string
	Names   []string
}

func NormalizeTrigger(raw string) string {
	stripped := strings.TrimPrefix(strings.TrimSpace(raw), "!")
	if i := strings.IndexFunc(stripped, unicode.IsSpace); i >= 0 {
		stripped = stripped[:i]
	}
	return strings.ToLower(stripped)
}

func ParseDisabledTriggers(raw string) TriggerSet {
	out := TriggerSet{}
	for _, part := range strings.Split(raw, ",") {
		if name := NormalizeTrigger(part); name != "" {
			out[name] = struct{}{}
		}
	}
	return out
}

func (s TriggerSet) names() []string {
	return slices.Collect(maps.Keys(s))
}

func (s TriggerSet) permits(name string) bool {
	if s == nil {
		return true
	}
	_, ok := s[name]
	return ok
}

func FormatDisabledTriggers(disabled []string, allowed TriggerSet) string {
	out := TriggerSet{}
	for _, raw := range disabled {
		if name := NormalizeTrigger(raw); name != "" && allowed.permits(name) {
			out[name] = struct{}{}
		}
	}
	names := out.names()
	slices.Sort(names)
	return strings.Join(names, ",")
}

func ToggleTriggersInList(raw string, triggers []string, enabled bool, allowed TriggerSet) string {
	disabled := ParseDisabledTriggers(raw)
	for _, item := range triggers {
		name := NormalizeTrigger(item)
		switch {
		case name == "":
		case enabled:
			delete(disabled, name)
		default:
			disabled[name] = struct{}{}
		}
	}
	return FormatDisabledTriggers(disabled.names(), allowed)
}

func (d ModuleDef) claimCommandTriggers(command CommandInfo, seen TriggerSet) []string {
	head := NormalizeTrigger(command.Trigger)
	if _, claimed := seen[head]; head == "" || claimed {
		return []string{}
	}
	owned := []string{}
	for _, raw := range append([]string{head}, command.Aliases...) {
		name := NormalizeTrigger(raw)
		if _, claimed := seen[name]; name != "" && !claimed {
			seen[name] = struct{}{}
			owned = append(owned, name)
		}
	}
	return owned
}

func (d ModuleDef) CommandTriggerMap() []TriggerRow {
	var rows []TriggerRow
	seen := TriggerSet{}
	for _, command := range d.Commands {
		names := d.claimCommandTriggers(command, seen)
		if i := slices.IndexFunc(rows, func(r TriggerRow) bool { return r.Trigger == command.Trigger }); i >= 0 {
			rows[i].Names = names
			continue
		}
		rows = append(rows, TriggerRow{Trigger: command.Trigger, Names: names})
	}
	return rows
}

func (d ModuleDef) AllowedTriggers() TriggerSet {
	allowed := TriggerSet{}
	if !d.Toggleable() {
		return allowed
	}
	for _, row := range d.CommandTriggerMap() {
		for _, name := range row.Names {
			allowed[name] = struct{}{}
		}
	}
	return allowed
}
