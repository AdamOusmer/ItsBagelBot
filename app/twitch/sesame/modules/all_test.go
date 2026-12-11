// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"slices"
	"testing"

	"ItsBagelBot/app/twitch/sesame/engine"
	"ItsBagelBot/app/twitch/sesame/module"
	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func allRegistry(t *testing.T) (*engine.Registry, []module.Module) {
	t.Helper()
	d := engine.Deps{
		Special: engine.NewSpecialSet(""),
		Live:    &fakeLive{},
		Greet:   &fakeGreet{},
	}
	mods := All(d)
	require.NotEmpty(t, mods)
	return engine.NewRegistry(zap.NewNop(), mods...), mods
}

func TestAllBuildsAndIndexes(t *testing.T) {
	reg, _ := allRegistry(t)

	_, ok := reg.Command("ping")
	assert.True(t, ok)
	for _, event := range []string{"channel.chat.message", "channel.raid", "stream.online"} {
		assert.NotEmpty(t, reg.For(event), event)
	}
}

const roleLeadModerator = module.RoleLeadModerator

var variableOnlyModules = []string{"stream", "timers", "counters", "accountage", "followage", "clip", "title", "game", "tags", "commercial", "marker", "uptime"}

func moduleKey(name, firstCommand string) string {
	if name == "" && firstCommand != "" {
		return "~" + firstCommand
	}
	return name
}

func firstOf(names []string) string {
	return append(names, "")[0]
}

func registeredKeys(mods []module.Module) []string {
	keys := make([]string, len(mods))
	for i, m := range mods {
		names := make([]string, len(m.Commands))
		for j, c := range m.Commands {
			names[j] = c.Name
		}
		keys[i] = moduleKey(m.Name, firstOf(names))
	}
	return keys
}

func catalogKeys() []string {
	keys := slices.Clone(variableOnlyModules)
	for _, rm := range catalog.RuntimeModules() {
		names := make([]string, len(rm.Commands))
		for j, c := range rm.Commands {
			names[j] = c.Name
		}
		keys = append(keys, moduleKey(rm.Name, firstOf(names)))
	}
	return keys
}

func TestEveryRegisteredModuleIsInTheCatalogRegistry(t *testing.T) {
	_, mods := allRegistry(t)
	got := slices.DeleteFunc(registeredKeys(mods), func(key string) bool { return key == "" })
	want := slices.DeleteFunc(catalogKeys(), func(key string) bool { return key == "" })
	slices.Sort(got)
	slices.Sort(want)
	assert.Equal(t, want, got)
}

// The pipeline derives its automations premium gate from this chat entry; losing it would run saved recipes for free accounts.
func TestAutomationsBetaGateIsVisibleOnChat(t *testing.T) {
	reg, _ := allRegistry(t)
	i := slices.IndexFunc(reg.For("channel.chat.message"), func(m module.Module) bool { return m.Name == engine.AutomationsModuleName })
	require.GreaterOrEqual(t, i, 0)
	assert.True(t, reg.For("channel.chat.message")[i].Beta)
}

func TestDrawClaimsStandaloneJoinBeforeQueue(t *testing.T) {
	reg, _ := allRegistry(t)
	bound, ok := reg.Command("join")
	require.True(t, ok)
	assert.Equal(t, drawModuleName, bound.Owner.Name)
	assert.True(t, bound.Cmd.Yield)
}

func TestLoyaltyAloneOwnsLeaderboard(t *testing.T) {
	reg, _ := allRegistry(t)
	for _, trigger := range []string{"leaderboard", "top"} {
		owners := reg.Commands()[trigger]
		require.Len(t, owners, 1, trigger)
		assert.Equal(t, "loyalty", owners[0].Owner.Name, trigger)
	}
}
