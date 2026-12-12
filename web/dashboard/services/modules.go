// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"maps"
	"slices"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/platform/rpc"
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

func IndexModules(rows []contract.ModuleView) map[string]*contract.ModuleView {
	byName := make(map[string]*contract.ModuleView, len(rows))
	for i := range rows {
		byName[rows[i].Name] = &rows[i]
	}
	return byName
}

type ModuleSettings struct {
	ID       string            `json:"id"`
	Enabled  bool              `json:"enabled"`
	Revision int               `json:"revision"`
	Config   map[string]string `json:"config"`
}

func EditorSettings(def catalog.ModuleDef, row *contract.ModuleView) ModuleSettings {
	config, revision := ModuleEditState(row)
	enabled := def.DefaultEnabled
	if row != nil {
		enabled = row.IsEnabled
	}
	return ModuleSettings{ID: def.ID, Enabled: enabled, Revision: revision, Config: config}
}

func (s *Services) ModuleParentEnabled(ctx context.Context, userID twitchID, parentID string) (bool, error) {
	rows, err := s.ListModules(ctx, userID)
	row, _ := moduleRow(rows, parentID)
	return row.IsEnabled, err
}

func (s *Services) DisableChildren(ctx context.Context, userID twitchID, parentID string) error {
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

type ModuleWriter interface {
	ListModulesForEditing(context.Context, string) ([]contract.ModuleView, error)
	PatchModule(context.Context, ModulePatch) (ModulePatchResult, error)
}

type ModuleConfigEdit struct {
	UserID  string
	Name    string
	Partial map[string]any
	Rebase  func(current contract.ModuleView, patch *ModulePatch) error
}

func (e ModuleConfigEdit) patch(ctx context.Context, store ModuleWriter) (ModulePatch, error) {
	rows, err := store.ListModulesForEditing(ctx, e.UserID)
	if err != nil {
		return ModulePatch{}, err
	}
	row, _ := moduleRow(rows, e.Name)
	patch := ModulePatch{UserID: e.UserID, Name: e.Name, IsEnabled: row.IsEnabled, ExpectedRev: &row.Revision, Partial: e.Partial}
	if e.Rebase != nil {
		patch.Partial = make(map[string]any, len(e.Partial)+1)
		maps.Copy(patch.Partial, e.Partial)
		err = e.Rebase(row, &patch)
	}
	return patch, err
}

func (e ModuleConfigEdit) Apply(ctx context.Context, store ModuleWriter) error {
	for range 2 {
		patch, err := e.patch(ctx, store)
		if err != nil {
			return err
		}
		result, err := store.PatchModule(ctx, patch)
		if err != nil || !result.Conflict {
			return err
		}
	}
	return rpc.Refusal("module settings changed", rpc.CodeConflict)
}

func (s *Services) PatchModuleConfig(ctx context.Context, userID twitchID, name string, partial map[string]any) error {
	edit := ModuleConfigEdit{UserID: userID, Name: name, Partial: partial}
	return edit.Apply(ctx, s)
}
