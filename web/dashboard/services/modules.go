// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"slices"
	"strings"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"
)

type TriggerEdit struct {
	Before *string
	Next   string
}

type SavedTriggers struct {
	List     string
	Revision int
}

func (e TriggerEdit) appliedTo(stored string, allowed catalog.TriggerSet) string {
	without := func(list, names string) string {
		return catalog.ToggleTriggersInList(list, strings.Split(names, ","), true, allowed)
	}
	before := *cmp.Or(e.Before, &stored)
	kept := without(stored, without(before, e.Next))
	return catalog.ToggleTriggersInList(kept, strings.Split(without(e.Next, before), ","), false, allowed)
}

func emptyIfNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func ModuleRow(rows []contract.ModuleView, name string) *contract.ModuleView {
	at := slices.IndexFunc(rows, func(row contract.ModuleView) bool { return row.Name == name })
	if at < 0 {
		return nil
	}
	row := rows[at]
	return &row
}

func (s *Services) SaveDisabledTriggers(ctx context.Context, userID twitchID, moduleID string, edit TriggerEdit) (SavedTriggers, error) {
	def, _ := catalog.Module(moduleID)
	saved := SavedTriggers{}
	err := s.editModule(ctx, userID, moduleID, func(rows []contract.ModuleView) (ModulePatch, error) {
		blob := ModuleBlobFromRows(rows, moduleID)
		_, revision := ModuleEditState(ModuleRow(rows, moduleID))
		saved.List = edit.appliedTo(configText(blob.Configs, catalog.DisabledTriggersKey), def.AllowedTriggers())
		saved.Revision = revision + 1
		return ModulePatch{IsEnabled: blob.Enabled, Partial: map[string]any{catalog.DisabledTriggersKey: saved.List}, configOnly: true}, nil
	})
	return saved, err
}

func (s *Services) ModuleParentEnabled(ctx context.Context, userID twitchID, parentID string) (bool, error) {
	rows, err := s.ListModules(ctx, userID)
	row := ModuleRow(rows, parentID)
	return row != nil && row.IsEnabled, err
}

func (s *Services) DisableChildren(ctx context.Context, userID twitchID, parentID string) error {
	rows, err := s.ListModules(ctx, userID)
	if err != nil {
		return err
	}
	for _, child := range catalog.Children(parentID) {
		row := ModuleRow(rows, child.ID)
		if row == nil || !row.IsEnabled {
			continue
		}
		if _, err := s.SetModuleEnabled(ctx, userID, child.ID, false); err != nil {
			return err
		}
	}
	return nil
}

func (s *Services) ApplyFeaturePreset(ctx context.Context, userID twitchID, preset catalog.FeaturePreset, picked []string) ([]catalog.FeatureChange, error) {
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
