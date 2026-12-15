// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import (
	"strings"

	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/internal/projection"
	"ItsBagelBot/pkg/codec"
)

type disabledTriggers map[module.ModuleName]string

func disabledLookup(views map[string]projection.ModuleView) func(module.ModuleName, module.TriggerName) bool {
	disabled := compileDisabledTriggers(views)
	if len(disabled) == 0 {
		return nil
	}
	return disabled.contains
}

func compileDisabledTriggers(views map[string]projection.ModuleView) disabledTriggers {
	var disabled disabledTriggers
	for name, view := range views {
		entries := readDisabledTriggers(view.Configs)
		if entries == "" {
			continue
		}
		if disabled == nil {
			disabled = make(disabledTriggers)
		}
		disabled[module.ModuleName(name)] = entries
	}
	return disabled
}

func readDisabledTriggers(raw codec.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var cfg struct {
		DisabledTriggers string `json:"disabledTriggers"`
	}
	if codec.Unmarshal(raw, &cfg) != nil {
		return ""
	}
	return cfg.DisabledTriggers
}

func (d disabledTriggers) contains(name module.ModuleName, trigger module.TriggerName) bool {
	entries := d[name]
	if entries == "" {
		return false
	}
	for entry := range strings.SplitSeq(entries, ",") {
		entry = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(entry), "!"))
		if entry != "" && strings.EqualFold(entry, string(trigger)) {
			return true
		}
	}
	return false
}
