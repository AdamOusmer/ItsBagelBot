// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog_test

import (
	"slices"
	"testing"

	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
)

func trialReadOnlyTriggers() []string {
	var out []string
	for _, m := range catalog.RuntimeModules() {
		for _, c := range m.Commands {
			if c.TrialReadOnly {
				out = append(append(out, c.Name), c.Aliases...)
			}
		}
	}
	slices.Sort(out)
	return out
}

func TestTrialReadOnlyCommands(t *testing.T) {
	want := []string{
		"ping", "itsbagelbot", "clip", "accountage",
		"bagels", "fed", "bagelcount", "bagelboard", "feedboard", "bagellb",
		"title", "settitle", "game", "setgame", "tags", "settags", "commercial", "ad", "marker",
	}
	slices.Sort(want)
	assert.Equal(t, want, trialReadOnlyTriggers())
}

func TestParentOf(t *testing.T) {
	cases := map[string]struct {
		parent string
		ok     bool
	}{
		catalog.ModGamble:  {catalog.ModLoyalty, true},
		catalog.ModDuel:    {catalog.ModLoyalty, true},
		catalog.ModRaffle:  {catalog.ModLoyalty, true},
		catalog.ModLoyalty: {},
		"nothing":          {},
	}
	for id, want := range cases {
		parent, ok := catalog.ParentOf(id)
		assert.Equal(t, want.parent, parent, id)
		assert.Equal(t, want.ok, ok, id)
	}
}

func TestAccessorsReturnDeepCopies(t *testing.T) {
	gamble, _ := catalog.Module(catalog.ModGamble)
	gamble.Settings[0].Label = "changed"
	gamble.Replies[0].Tokens[0].Name = "changed"

	builtin, _ := catalog.Builtin("title")
	builtin.Aliases[0] = "changed"
	builtin.Usage[0] = "changed"

	editors, _ := catalog.RuntimeModuleByKey(catalog.ModStreamEditors)
	editors.Commands[0].Aliases[0] = "changed"

	freshGamble, _ := catalog.Module(catalog.ModGamble)
	freshBuiltin, _ := catalog.Builtin("title")
	freshEditors, _ := catalog.RuntimeModuleByKey(catalog.ModStreamEditors)

	assert.NotEqual(t, "changed", freshGamble.Settings[0].Label)
	assert.NotEqual(t, "changed", freshGamble.Replies[0].Tokens[0].Name)
	assert.NotEqual(t, "changed", freshBuiltin.Usage[0])
	assert.Equal(t, []string{"settitle"}, freshBuiltin.Aliases)
	assert.Equal(t, []string{"settitle"}, freshEditors.Commands[0].Aliases)
}
