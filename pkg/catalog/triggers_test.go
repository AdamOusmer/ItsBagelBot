// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog_test

import (
	"slices"
	"testing"

	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
)

func TestDisabledTriggersKey(t *testing.T) {
	assert.Equal(t, "disabledTriggers", catalog.DisabledTriggersKey)
}

func TestNormalizeTrigger(t *testing.T) {
	tests := []struct{ raw, want string }{
		{"!bagels", "bagels"},
		{"  !BagelCount  ", "bagelcount"},
		{"fed", "fed"},
		{"!mraffle [amount] [seconds] [winners]", "mraffle"},
		{"!cmd add <name> <response>", "cmd"},
		{"!", ""},
		{"   ", ""},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			assert.Equal(t, tt.want, catalog.NormalizeTrigger(tt.raw))
		})
	}
}

func sortedNames(set catalog.TriggerSet) []string {
	out := []string{}
	for name := range set {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func TestParseDisabledTriggers(t *testing.T) {
	tests := []struct {
		raw  string
		want []string
	}{
		{"", []string{}},
		{" !Fed , bagelcount, , !fed ", []string{"bagelcount", "fed"}},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			assert.Equal(t, tt.want, sortedNames(catalog.ParseDisabledTriggers(tt.raw)))
		})
	}
}

func TestFormatDisabledTriggers(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		allowed catalog.TriggerSet
		want    string
	}{
		{"unfiltered", []string{"!Fed", "bagelcount", "fed", "", " ! "}, nil, "bagelcount,fed"},
		{"filtered", []string{"fed", "unknown", "bagels"}, catalog.TriggerSet{"bagels": {}, "fed": {}}, "bagels,fed"},
		{"empty", nil, catalog.TriggerSet{"bagels": {}}, ""},
		{"empty allowed set drops everything", []string{"fed"}, catalog.TriggerSet{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, catalog.FormatDisabledTriggers(tt.input, tt.allowed))
		})
	}
}

func TestToggleTriggersInList(t *testing.T) {
	allowed := catalog.TriggerSet{"bagels": {}, "fed": {}, "bagelcount": {}, "bagelboard": {}}
	tests := []struct {
		raw      string
		triggers []string
		enabled  bool
		want     string
	}{
		{"", []string{"!fed"}, false, "fed"},
		{"fed", []string{"!bagelcount"}, false, "bagelcount,fed"},
		{"bagelcount,fed", []string{"fed"}, true, "bagelcount"},
		{"fed", []string{"!fed"}, true, ""},
		{"stale,fed", []string{"bagels"}, false, "bagels,fed"},
		{"", []string{"!bagels", "!fed", "!bagelcount"}, false, "bagelcount,bagels,fed"},
		{"bagelboard,bagelcount,bagels,fed", []string{"bagels", "fed"}, true, "bagelboard,bagelcount"},
		{"bagels", []string{"!bagels", ""}, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, catalog.ToggleTriggersInList(tt.raw, tt.triggers, tt.enabled, allowed))
		})
	}
}

func TestCommandTriggerMap(t *testing.T) {
	custom := catalog.ModuleDef{Commands: []catalog.CommandInfo{
		{Trigger: "!alpha", Aliases: []string{"!beta", "!alpha", ""}},
		{Trigger: "!beta <arg>", Aliases: []string{"!gamma"}},
	}}
	tests := []struct {
		name string
		def  catalog.ModuleDef
		want []catalog.TriggerRow
	}{
		{"head commands with aliases leave subcommand rows empty", mustModule(t, catalog.ModCmd), []catalog.TriggerRow{
			{Trigger: "!cmd", Names: []string{"cmd", "cmds", "command", "commands"}},
			{Trigger: "!cmd add <name> <response>", Names: []string{}},
			{Trigger: "!cmd edit <name> <response>", Names: []string{}},
			{Trigger: "!cmd remove <name>", Names: []string{}},
			{Trigger: "!cmd disable <name>", Names: []string{}},
			{Trigger: "!cmd enable <name>", Names: []string{}},
			{Trigger: "!cmd perm <name> <level>", Names: []string{}},
		}},
		{"repeated aliases across rows are claimed once", custom, []catalog.TriggerRow{
			{Trigger: "!alpha", Names: []string{"alpha", "beta"}},
			{Trigger: "!beta <arg>", Names: []string{}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.def.CommandTriggerMap())
		})
	}
	assert.Equal(t, []string{"alpha", "beta"}, sortedNames(custom.AllowedTriggers()))
	assert.Empty(t, mustModule(t, catalog.ModStream).AllowedTriggers())
}
