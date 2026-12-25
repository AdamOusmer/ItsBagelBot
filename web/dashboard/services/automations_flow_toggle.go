// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strconv"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	flow "ItsBagelBot/pkg/automation"
)

type FlowToggle struct {
	Enabled  bool
	Expected *string
}

func (t FlowToggle) stale(current string) bool { return t.Expected != nil && *t.Expected != current }

func (t FlowToggle) revision() *int64 {
	if t.Expected == nil {
		return nil
	}
	n, _ := strconv.ParseInt(*t.Expected, 10, 64)
	return &n
}

func (f *FlowStore) toggleReward(ctx context.Context, userID, id string, toggle FlowToggle) (FlowResult, error) {
	row, err := f.s.AutomationGet(ctx, userID, id)
	if err != nil || row == nil {
		return FlowResult{}, err
	}
	if toggle.stale(strconv.FormatInt(row.Revision, 10)) {
		return flowToggleStale, nil
	}
	if toggle.Enabled && len(flow.SetupGaps(row.Definition)) > 0 {
		return FlowResult{Reason: "needs_setup"}, nil
	}
	synced, err := f.s.SetRewardEnabled(ctx, RewardOwner{UserID: userID, RecipeID: id}, row.Definition, toggle.Enabled)
	if err != nil || synced.Failure != "" {
		return FlowResult{Reason: "failed", Error: synced.Failure}, err
	}
	return FlowResult{Warnings: synced.Warnings}, nil
}

func (f *FlowStore) toggleAutomation(ctx context.Context, userID string, ref flow.FlowRef, toggle FlowToggle) (FlowResult, error) {
	id := ref.ID
	reward, err := f.toggleReward(ctx, userID, id, toggle)
	if err != nil || !reward.OK() {
		return reward, err
	}
	written, err := f.s.AutomationSetEnabled(ctx, userID, AutomationToggle{ID: id, Enabled: toggle.Enabled, ExpectedRevision: toggle.revision()})
	if err != nil {
		return FlowResult{}, err
	}
	if !written.OK {
		return flowToggleFailure(written), nil
	}
	if toggle.Enabled {
		if err := f.turnOnAutomations(ctx, userID); err != nil {
			return FlowResult{}, err
		}
	}
	return FlowResult{Enabled: toggle.Enabled, Revision: strconv.FormatInt(written.Automation.Revision, 10), Warnings: reward.Warnings}, nil
}

func flowToggleFailure(w AutomationWrite) FlowResult {
	if w.Conflict {
		return flowToggleStale
	}
	if w.Code == domainrpc.CodeNotFound {
		return flowToggleMissing
	}
	return FlowResult{Reason: "failed", Error: flowFailureText(w.Error, w.Code, "toggle failed")}
}

func (f *FlowStore) toggleCommand(ctx context.Context, userID string, ref flow.FlowRef, toggle FlowToggle) (FlowResult, error) {
	name := ref.Name
	row, err := f.commandNamed(ctx, userID, name)
	if err != nil || row == nil {
		return flowToggleMissing, err
	}
	if toggle.stale(flowCommandToken(*row)) {
		return flowToggleStale, nil
	}
	if row.IsActive != toggle.Enabled {
		stored, err := f.p.FlowCommandUpsert(ctx, userID, flowCommandInputOf(flowSimpleCommand(*row), toggle.Enabled, row), name)
		if err != nil {
			return FlowResult{}, err
		}
		row = &stored
	}
	return FlowResult{Enabled: toggle.Enabled, Revision: flowCommandToken(*row), Warnings: []string{}}, nil
}

func (f *FlowStore) toggleAlert(ctx context.Context, userID string, alert flow.AlertKey, toggle FlowToggle) (FlowResult, error) {
	enabled := toggle.Enabled
	row, err := f.alertsRow(ctx, userID)
	if err != nil {
		return FlowResult{}, err
	}
	if toggle.stale(flowToken(flowAlertStateOf(alert, row).configured)) {
		return flowToggleStale, nil
	}
	conflict, err := f.p.FlowModulePatch(ctx, flowAlertsPatch(userID, enabled, flowAlertSwitch(alert, enabled), row))
	if conflict {
		return flowToggleStale, nil
	}
	if err != nil {
		return FlowResult{}, err
	}
	after, err := f.alertsRow(ctx, userID)
	if err != nil {
		return FlowResult{}, err
	}
	return FlowResult{Enabled: enabled, Revision: flowToken(flowAlertStateOf(alert, after).configured), Warnings: flowAlertWarnings(enabled, row)}, nil
}

func (f *FlowStore) SetEnabled(ctx context.Context, userID string, ref flow.FlowRef, toggle FlowToggle) FlowResult {
	switch ref.Layer {
	case "automation":
		return flowOutcome(f.toggleAutomation(ctx, userID, ref, toggle))
	case "command":
		return flowOutcome(f.toggleCommand(ctx, userID, ref, toggle))
	}
	return flowOutcome(f.toggleAlert(ctx, userID, ref.Alert, toggle))
}

func flowOutcome(result FlowResult, err error) FlowResult {
	if err != nil {
		return flowFailed(err)
	}
	return result
}

func (f *FlowStore) removeCommand(ctx context.Context, userID string, ref flow.FlowRef) (FlowResult, error) {
	row, err := f.commandNamed(ctx, userID, ref.Name)
	if err != nil || row == nil {
		return flowRefuse("not_found"), err
	}
	return FlowResult{}, f.p.FlowCommandDelete(ctx, userID, *row)
}

func (f *FlowStore) removeAutomation(ctx context.Context, userID string, ref flow.FlowRef) (FlowResult, error) {
	id := ref.ID
	row, err := f.s.AutomationGet(ctx, userID, id)
	if err != nil || row == nil {
		return flowRefuse("not_found"), err
	}
	failure, err := f.s.DeleteManagedReward(ctx, RewardOwner{UserID: userID, RecipeID: id}, row.Definition)
	if err != nil || failure != "" {
		return FlowResult{Reason: "failed", Error: failure}, err
	}
	deleted, err := f.s.AutomationDelete(ctx, userID, id)
	if err != nil || deleted {
		return FlowResult{}, err
	}
	return flowRefuse("not_found"), nil
}

func (f *FlowStore) Delete(ctx context.Context, userID string, ref flow.FlowRef) FlowResult {
	switch ref.Layer {
	case "alert":
		return flowRefuse("not_deletable")
	case "command":
		return flowOutcome(f.removeCommand(ctx, userID, ref))
	}
	return flowOutcome(f.removeAutomation(ctx, userID, ref))
}
