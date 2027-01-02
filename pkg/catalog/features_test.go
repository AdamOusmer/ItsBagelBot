// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog_test

import (
	"slices"
	"testing"

	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
)

func row(name string, enabled bool) catalog.FeatureRow {
	return catalog.FeatureRow{Name: name, Enabled: enabled}
}

func change(name string, enabled bool) catalog.FeatureChange {
	return catalog.FeatureChange{Name: name, Enabled: enabled}
}

func namesOf(changes []catalog.FeatureChange) []string {
	out := make([]string, len(changes))
	for i, c := range changes {
		out[i] = c.Name
	}
	return out
}

func TestFeaturePresetChanges(t *testing.T) {
	tests := []struct {
		name   string
		preset catalog.FeaturePreset
		rows   []catalog.FeatureRow
		has    []catalog.FeatureChange
		hasNot []string
	}{
		{"start-new restores shipped switches", catalog.PresetStartNew,
			[]catalog.FeatureRow{row("clip", false), row("personality", false), row("songqueue", true), row("custom-command", true)},
			[]catalog.FeatureChange{change("clip", true), change("personality", true), change("songqueue", false)},
			[]string{"custom-command"}},
		{"quiet disables every enabled toggleable module and built-in", catalog.PresetQuiet,
			[]catalog.FeatureRow{row("clip", true), row("triggers", true), row("songqueue", true), row("custom-command", true)},
			[]catalog.FeatureChange{change("clip", false), change("triggers", false), change("songqueue", false)},
			[]string{"custom-command", "stream", "counters"}},
		{"songs disables shipped responders and enables the queue", catalog.PresetSongs, nil,
			[]catalog.FeatureChange{change("songqueue", true), change("personality", false), change("alerts", false), change("followage", false)},
			[]string{"stream", "counters"}},
		{"quiet leaves missing opt-ins alone", catalog.PresetQuiet,
			[]catalog.FeatureRow{row("triggers", true), row("songqueue", true), row("alerts", false)},
			[]catalog.FeatureChange{change("triggers", false), change("songqueue", false)},
			[]string{"alerts", "govee"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changes := catalog.FeaturePresetChanges(tt.preset, tt.rows)
			for _, want := range tt.has {
				assert.Contains(t, changes, want)
			}
			for _, name := range tt.hasNot {
				assert.NotContains(t, namesOf(changes), name)
			}
		})
	}
}

func TestImportPresetLeavesSavedStatesUntouched(t *testing.T) {
	assert.Empty(t, catalog.FeaturePresetChanges(catalog.PresetImport, []catalog.FeatureRow{row("clip", false)}))
}

func TestIntegratePresetDisablesBuiltinsExceptClip(t *testing.T) {
	rows := []catalog.FeatureRow{row("clip", false), row("songqueue", true), row("personality", false), row("custom-command", true)}
	changes := catalog.FeaturePresetChanges(catalog.PresetIntegrate, rows)
	var want []string
	for _, def := range catalog.BuiltinCommands() {
		if def.ID != "clip" && def.DefaultActive {
			want = append(want, def.ID)
		}
	}
	got := namesOf(changes)
	slices.Sort(got)
	slices.Sort(want)
	assert.Equal(t, want, got)
	for _, c := range changes {
		assert.False(t, c.Enabled, c.Name)
		rows = append(rows, row(c.Name, c.Enabled))
	}
	assert.Empty(t, catalog.FeaturePresetChanges(catalog.PresetIntegrate, rows))
}

func TestModuleFlags(t *testing.T) {
	_, hasStream := catalog.ModuleFlags(nil)["stream"]
	assert.False(t, hasStream)
	tests := []struct {
		name string
		rows []catalog.FeatureRow
		want map[string]bool
	}{
		{"defaults", nil, map[string]bool{"followage": true, "alerts": true, "songqueue": false}},
		{"saved rows win", []catalog.FeatureRow{row("songqueue", true), row("alerts", false), row("uptime", false)},
			map[string]bool{"songqueue": true, "alerts": false, "uptime": false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := catalog.ModuleFlags(tt.rows)
			for id, want := range tt.want {
				assert.Equal(t, want, flags[id], id)
			}
		})
	}
}

func TestWithBetaLocks(t *testing.T) {
	flags := map[string]bool{"automations": true, "alerts": true}
	tests := []struct {
		premium bool
		want    map[string]bool
	}{
		{false, map[string]bool{"automations": false, "alerts": true}},
		{true, map[string]bool{"automations": true, "alerts": true}},
	}
	for _, tt := range tests {
		got := catalog.WithBetaLocks(flags, tt.premium)
		assert.Equal(t, tt.want["automations"], got["automations"])
		assert.Equal(t, tt.want["alerts"], got["alerts"])
	}
}

func TestBuiltinCommands(t *testing.T) {
	tests := []struct {
		id    string
		perm  catalog.Perm
		on    bool
		alias []string
	}{
		{"accountage", catalog.PermEveryone, true, nil},
		{"tts", catalog.PermEveryone, false, nil},
		{"title", catalog.PermLeadMod, true, []string{"settitle"}},
		{"commercial", catalog.PermLeadMod, true, []string{"ad"}},
		{"clip", catalog.PermEveryone, true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			def, ok := catalog.Builtin(tt.id)
			assert.True(t, ok)
			assert.Equal(t, []any{tt.perm, tt.on, tt.alias}, []any{def.DefaultPerm, def.DefaultActive, def.Aliases})
			assert.True(t, catalog.IsBuiltinName(tt.id))
		})
	}
	assert.False(t, catalog.IsBuiltinName("custom"))
}

func TestBuiltinPreviewsAreNamespaced(t *testing.T) {
	title, _ := catalog.Builtin("title")
	clip, _ := catalog.Builtin("clip")
	assert.Equal(t, []string{"@{title:user} updated the title to: {title:title}", "title:user", "replyVars.builtin.clip.clip.hint"},
		[]string{title.Preview, title.Tokens[0].Name, clip.Tokens[0].HintKey})
}

func TestPickedFeaturesStayOn(t *testing.T) {
	picked := []string{"mcsr", "valorant", "songqueue"}
	tests := []struct {
		name   string
		preset catalog.FeaturePreset
		off    string
		want   []catalog.FeatureChange
	}{
		{"quiet", catalog.PresetQuiet, "mcsr", []catalog.FeatureChange{change("mcsr", true)}},
		{"integrate", catalog.PresetIntegrate, "valorant", []catalog.FeatureChange{change("valorant", true)}},
		{"start-new", catalog.PresetStartNew, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := make([]catalog.FeatureRow, len(picked))
			for i, name := range picked {
				rows[i] = row(name, name != tt.off)
			}
			changes := catalog.FeaturePresetChanges(tt.preset, rows, picked...)
			got := slices.DeleteFunc(changes, func(c catalog.FeatureChange) bool { return !slices.Contains(picked, c.Name) })
			if len(got) == 0 {
				got = nil
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
