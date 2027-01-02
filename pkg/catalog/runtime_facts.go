// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import (
	"slices"
	"strings"
)

var runtimeKeysOf = map[string][]string{
	ModStream:   {ModStreamEditors},
	ModGiveaway: {ModGiveaway, ModDraw},
	ModRaffle:   {ModRaffle, ModDraw},
}

func (c CommandInfo) bareName() (string, bool) {
	name, found := strings.CutPrefix(c.Trigger, "!")
	return name, found && name != "" && !strings.ContainsAny(name, " <[@")
}

func (d ModuleDef) runtimeCommand(info CommandInfo) (RuntimeCommand, bool) {
	name, bare := info.bareName()
	if !bare {
		return RuntimeCommand{}, false
	}
	keys, mapped := runtimeKeysOf[d.ID]
	if !mapped {
		keys = []string{d.ID}
	}
	for _, key := range keys {
		m, ok := RuntimeModuleByKey(key)
		if !ok {
			continue
		}
		if c, found := m.Command(name); found {
			return c, true
		}
	}
	return RuntimeCommand{}, false
}

func (c CommandInfo) withRuntime(r RuntimeCommand) CommandInfo {
	if r.Perm != PermEveryone && c.Perm == "" {
		c.Perm = r.Perm
	}
	c.Aliases = nil
	for _, alias := range r.Aliases {
		c.Aliases = append(c.Aliases, "!"+alias)
	}
	return c
}

func withRuntimeFacts(def ModuleDef) ModuleDef {
	commands := slices.Clone(def.Commands)
	for i, info := range commands {
		if runtime, ok := def.runtimeCommand(info); ok {
			commands[i] = info.withRuntime(runtime)
		}
	}
	def.Commands = commands
	return def
}
