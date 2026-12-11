// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services_test

import (
	"maps"
	"testing"

	contract "ItsBagelBot/internal/domain/rpc/projection"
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
