// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
)

func emptyIfNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func moduleRow(rows []contract.ModuleView, name string) (contract.ModuleView, bool) {
	at := slices.IndexFunc(rows, func(row contract.ModuleView) bool { return row.Name == name })
	if at < 0 {
		return contract.ModuleView{}, false
	}
	return rows[at], true
}

func (s *Services) ModuleParentEnabled(ctx context.Context, userID, parentID string) (bool, error) {
	rows, err := s.ListModules(ctx, userID)
	row, _ := moduleRow(rows, parentID)
	return row.IsEnabled, err
}

func (s *Services) DisableChildren(ctx context.Context, userID, parentID string) error {
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return err
	}
	for _, child := range catalog.Children(parentID) {
		row, found := moduleRow(rows, child.ID)
		if !found || !row.IsEnabled {
			continue
		}
		if _, err := s.PatchModule(ctx, ModulePatch{UserID: userID, Name: child.ID, IsEnabled: false, Partial: map[string]any{}}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Services) ApplyFeaturePreset(ctx context.Context, userID string, preset catalog.FeaturePreset, picked []string) ([]catalog.FeatureChange, error) {
	if preset == catalog.PresetImport {
		return nil, nil
	}
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return nil, err
	}
	feature := make([]catalog.FeatureRow, len(rows))
	for i, row := range rows {
		feature[i] = catalog.FeatureRow{Name: row.Name, Enabled: row.IsEnabled}
	}
	changes := catalog.FeaturePresetChanges(preset, feature, picked...)
	for _, change := range changes {
		if _, err := s.SetModuleEnabled(ctx, userID, change.Name, change.Enabled); err != nil {
			return changes, err
		}
	}
	return changes, nil
}
