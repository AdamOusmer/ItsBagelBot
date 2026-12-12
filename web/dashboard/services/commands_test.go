// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"maps"
	"reflect"
	"testing"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"

	"ItsBagelBot/web/dashboard/services"
)

func TestModuleEditState(t *testing.T) {
	cases := []struct {
		name         string
		row          *contract.ModuleView
		wantConfig   map[string]string
		wantRevision int
	}{
		{"row revision beats a stale mirror", &contract.ModuleView{Name: "duel", IsEnabled: true, Revision: 8, Configs: codec.RawMessage(`{"__rev":5,"minStake":10}`)}, map[string]string{"minStake": "10"}, 8},
		{"a row with no config", &contract.ModuleView{Name: "duel", IsEnabled: true, Revision: 1}, map[string]string{}, 1},
		{"legacy reply reads the mirror", &contract.ModuleView{Name: "duel", Configs: codec.RawMessage(`{"__rev":3}`)}, map[string]string{}, 3},
		{"no row", nil, map[string]string{}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			config, revision := services.ModuleEditState(c.row)
			if revision != c.wantRevision || !maps.Equal(config, c.wantConfig) {
				t.Fatalf("got %v rev %d, want %v rev %d", config, revision, c.wantConfig, c.wantRevision)
			}
		})
	}
}

func TestEditorSettingsUsesStoredFlagsBeforeCatalogDefaults(t *testing.T) {
	rows := []contract.ModuleView{{Name: "duel", IsEnabled: true}, {Name: "raffle", Revision: 4}}
	index := services.IndexModules(rows)
	for _, tc := range []struct {
		id             string
		defaultEnabled bool
		enabled        bool
		revision       int
	}{
		{"duel", false, true, 0},
		{"raffle", true, false, 4},
		{"absent", true, true, 0},
	} {
		def := catalog.ModuleDef{ID: tc.id, DefaultEnabled: tc.defaultEnabled}
		got := services.EditorSettings(def, index[tc.id])
		want := services.ModuleSettings{ID: tc.id, Enabled: tc.enabled, Revision: tc.revision, Config: map[string]string{}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}
