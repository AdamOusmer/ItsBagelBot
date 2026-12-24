// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"context"
	"sort"
	"testing"

	"ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/event/data"
	"ItsBagelBot/internal/projection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeOwner struct {
	automations []automation.Automation
	reads       int
	duringRead  func()
}

func (f *fakeOwner) Automations(context.Context, uint64) ([]automation.Automation, error) {
	f.reads++
	if during := f.duringRead; during != nil {
		f.duringRead = nil
		during()
	}
	return f.automations, nil
}

func automationIDs(list []automation.Automation) []string {
	ids := make([]string, 0, len(list))
	for _, a := range list {
		ids = append(ids, a.ID)
	}
	sort.Strings(ids)
	return ids
}

func TestAutomationChangesHydrateOnceThenApplyEachChange(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	owner := &fakeOwner{automations: []automation.Automation{{ID: "a1", UserID: 7, Name: "one"}, {ID: "a2", UserID: 7, Name: "two"}}}
	p := NewProjector(Deps{Store: store, Owner: owner, Log: zap.NewNop()})
	ctx := t.Context()

	require.NoError(t, p.HandleAutomationChanged(message(t, "m1", data.AutomationChangedDTO{UserID: 7, ID: "a2", Automation: &automation.Automation{ID: "a2", UserID: 7, Name: "two"}})))
	list, projected, err := store.GetAutomations(ctx, 7)
	require.NoError(t, err)
	assert.True(t, projected)
	assert.Equal(t, []string{"a1", "a2"}, automationIDs(list))

	require.NoError(t, p.HandleAutomationChanged(message(t, "m2", data.AutomationChangedDTO{UserID: 7, ID: "a3", Automation: &automation.Automation{ID: "a3", UserID: 7, Name: "three"}})))
	require.NoError(t, p.HandleAutomationChanged(message(t, "m3", data.AutomationChangedDTO{UserID: 7, ID: "a1", Deleted: true})))
	list, _, err = store.GetAutomations(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, []string{"a2", "a3"}, automationIDs(list))
	assert.Equal(t, 1, owner.reads, "only the first change hydrates from the owner")

	require.NoError(t, p.HandleAutomationChanged(message(t, "m4", data.AutomationChangedDTO{UserID: 7})), "an event without an id is dropped")
}

func recipeSave(id string, revision int64, enabled bool) data.AutomationChangedDTO {
	return data.AutomationChangedDTO{UserID: 7, ID: id, Automation: &automation.Automation{ID: id, UserID: 7, Name: id, Revision: revision, Enabled: enabled}}
}

func enabledByID(list []automation.Automation) map[string]bool {
	states := make(map[string]bool, len(list))
	for _, a := range list {
		states[a.ID] = a.Enabled
	}
	return states
}

func TestTheNewestRecipeChangeWins(t *testing.T) {
	created, enabled, disabled := recipeSave("a1", 1, true), recipeSave("a1", 2, true), recipeSave("a1", 3, false)
	deleted := data.AutomationChangedDTO{ID: "a1", Deleted: true}
	store := projection.NewStore(testValkey(t))
	for i, tc := range []struct {
		name    string
		owned   []automation.Automation
		changes []data.AutomationChangedDTO
		want    map[string]bool
	}{
		{"disabled on a warm channel", []automation.Automation{*created.Automation}, []data.AutomationChangedDTO{created, disabled, enabled}, map[string]bool{"a1": false}},
		{"disabled on a cold channel", []automation.Automation{*disabled.Automation}, []data.AutomationChangedDTO{disabled, enabled}, map[string]bool{"a1": false}},
		{"deleted on a warm channel", []automation.Automation{*created.Automation}, []data.AutomationChangedDTO{created, deleted, enabled}, map[string]bool{}},
		{"deleted on a cold channel", nil, []data.AutomationChangedDTO{deleted, enabled}, map[string]bool{}},
		{"saved in order", []automation.Automation{*created.Automation}, []data.AutomationChangedDTO{created, enabled, disabled}, map[string]bool{"a1": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user := uint64(i + 1)
			p := NewProjector(Deps{Store: store, Owner: &fakeOwner{automations: tc.owned}, Log: zap.NewNop()})
			for _, change := range tc.changes {
				change.UserID = user
				require.NoError(t, p.HandleAutomationChanged(message(t, tc.name, change)))
			}
			list, projected, err := store.GetAutomations(t.Context(), user)
			require.NoError(t, err)
			assert.True(t, projected)
			assert.Equal(t, tc.want, enabledByID(list))
		})
	}
}

func TestARecipeDeletedDuringTheOwnerReadStaysDeleted(t *testing.T) {
	store := projection.NewStore(testValkey(t))
	kept := recipeSave("a2", 1, true)
	owner := &fakeOwner{automations: []automation.Automation{*recipeSave("a1", 1, true).Automation, *kept.Automation}}
	p := NewProjector(Deps{Store: store, Owner: owner, Log: zap.NewNop()})
	owner.duringRead = func() {
		require.NoError(t, p.HandleAutomationChanged(message(t, "m2", data.AutomationChangedDTO{UserID: 7, ID: "a1", Deleted: true})))
	}

	require.NoError(t, p.HandleAutomationChanged(message(t, "m1", kept)))
	list, _, err := store.GetAutomations(t.Context(), 7)
	require.NoError(t, err)
	assert.Equal(t, []string{"a2"}, automationIDs(list))
}
