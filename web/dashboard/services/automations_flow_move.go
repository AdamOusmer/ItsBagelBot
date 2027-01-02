// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"strconv"

	domain "ItsBagelBot/internal/domain/automation"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/internal/domain/rpc/projection"
	flow "ItsBagelBot/pkg/automation"
)

func flowAsNew(input SaveFlowInput) SaveFlowInput {
	input.Ref, input.ExpectedRev, input.HasExpectedRev = nil, "", false
	return input
}

func flowRevisionOf(input SaveFlowInput) *int64 {
	if !input.HasExpectedRev {
		return nil
	}
	n, _ := strconv.ParseInt(input.ExpectedRev, 10, 64)
	return &n
}

func (f *FlowStore) downgradeToCommand(ctx context.Context, req flowSave, row domain.Automation) (FlowResult, error) {
	req.input = flowAsNew(req.input)
	req.move = &commandsrpc.MoveRequest{Change: commandsrpc.ModuleChange{AutomationID: row.ID, Revision: row.Revision}}
	return f.writeCommand(ctx, req, "")
}

func (f *FlowStore) downgradeToAlert(ctx context.Context, req flowSave, id string) (FlowResult, error) {
	userID, input, target := req.userID, req.input, req.target
	module, err := f.alertsRow(ctx, userID)
	if err != nil {
		return FlowResult{}, err
	}
	refusal, err := f.alertRefusal(ctx, userID, flowAlertClaim{alert: target.Alert, message: target.Message, enabled: input.Enabled, row: module, exceptID: id})
	if refusal != nil || err != nil {
		return derefFlow(refusal), err
	}
	result, err := f.s.AutomationDowngradeAlert(ctx, userID, AlertDowngradeInput{ID: id, EnableKey: flowEnableKey(target.Alert), Message: target.Message, Enabled: input.Enabled, ExpectedRevision: flowRevisionOf(input), ExpectedModuleRev: flowModuleRev(module)})
	if err != nil {
		return FlowResult{}, err
	}
	if !result.OK {
		return flowDowngradeFailure(result), nil
	}
	loaded, err := f.Load(ctx, userID, flow.FlowRef{Layer: "alert", Alert: target.Alert})
	if err != nil {
		return FlowResult{}, err
	}
	return flowOK(*loaded, flowAlertWarnings(input.Enabled, module)), nil
}

func flowDowngradeFailure(r AlertDowngradeResult) FlowResult {
	if r.Conflict {
		return flowConflict
	}
	if r.Code == domainrpc.CodeNotFound {
		return flowRefuse("not_found")
	}
	return FlowResult{Reason: "failed", Error: flowFailureText(r.Error, r.Code, "save failed")}
}

func (f *FlowStore) replaceAutomationRow(ctx context.Context, req flowSave, row domain.Automation) (FlowResult, error) {
	switch req.target.Layer {
	case "command":
		return f.downgradeToCommand(ctx, req, row)
	case "alert":
		return f.downgradeToAlert(ctx, req, row.ID)
	}
	definition, err := f.s.keepCreatedReward(ctx, RewardOwner{UserID: req.userID, RecipeID: row.ID}, row.Definition, req.input.Definition)
	if err != nil {
		return FlowResult{}, err
	}
	req.input.Definition = definition
	return f.writeAutomation(ctx, req, flowRowRef{id: row.ID})
}

func (f *FlowStore) hideReplacedReward(ctx context.Context, owner RewardOwner, old, saved domain.Definition) []string {
	if triggerRewardID(old) == triggerRewardID(saved) {
		return nil
	}
	hidden, err := f.s.SetRewardEnabled(ctx, owner, old, false)
	if err != nil || hidden.Failure != "" {
		return []string{"reward_hide_failed"}
	}
	return hidden.Warnings
}

func (f *FlowStore) saveAutomationRow(ctx context.Context, req flowSave, id string) (FlowResult, error) {
	row, err := f.s.AutomationGet(ctx, req.userID, id)
	if err != nil || row == nil {
		return flowRefuse("not_found"), err
	}
	if flowStale(req.input, strconv.FormatInt(row.Revision, 10)) {
		return flowConflict, nil
	}
	result, err := f.replaceAutomationRow(ctx, req, *row)
	if err != nil || !result.OK() {
		return result, err
	}
	owner := RewardOwner{UserID: req.userID, RecipeID: id}
	result.Warnings = append(result.Warnings, f.hideReplacedReward(ctx, owner, row.Definition, result.Flow.Definition)...)
	return result, nil
}

func flowCommandReport(row projection.CommandView) FlowCommandUpgrade {
	return FlowCommandUpgrade{From: "command", Uses: row.Uses, UsesTokenInReply: flowUsesToken(row.Response), StreamOnlineOnly: row.StreamOnlineOnly, AllowedUserID: row.AllowedUserID, BumpCounter: row.BumpCounter}
}

func flowAlertReport(alert flow.AlertKey) FlowAlertUpgrade {
	hours := 0.0
	switch alert {
	case "sub":
		hours = flowSubRepeatGuardH
	case "follow":
		hours = 72
	}
	return FlowAlertUpgrade{From: "alert", Alert: alert, RepeatGuardWindowHours: hours, ResubsNoLongerCovered: alert == "sub"}
}

func (f *FlowStore) moveCommand(ctx context.Context, req flowSave, name string) (FlowResult, error) {
	userID, input := req.userID, req.input
	row, err := f.commandNamed(ctx, userID, name)
	if err != nil || row == nil {
		return flowRefuse("not_found"), err
	}
	if flowStale(input, flowCommandToken(*row)) {
		return flowConflict, nil
	}
	report := flowCommandReport(*row)
	if !input.ConfirmUpgrade {
		return FlowResult{Reason: "needs_upgrade", Upgrade: report}, nil
	}
	if row.CommandID < 1 || row.Revision < 1 {
		return flowConflict, nil
	}
	req.input = flowAsNew(input)
	req.move = &commandsrpc.MoveRequest{Command: commandsrpc.DashboardRequest{Name: row.Name, ExpectedID: row.CommandID, ExpectedRev: row.Revision}, Change: commandsrpc.ModuleChange{FromCommand: true}}
	written, err := f.saveNew(ctx, req, row.Name)
	written.Upgrade = report
	return written, err
}

func (f *FlowStore) moveAlertToSimple(ctx context.Context, req flowSave, report FlowAlertUpgrade) (FlowResult, error) {
	req.input = flowAsNew(req.input)
	written, err := f.saveNew(ctx, req, "")
	if err != nil || !written.OK() {
		return written, err
	}
	written.Upgrade = report
	if req.move != nil {
		return written, nil
	}
	off, err := f.toggleAlert(ctx, req.userID, report.Alert, FlowToggle{})
	if err != nil {
		return FlowResult{}, err
	}
	if !off.OK() {
		written.Warnings = append(written.Warnings, "alert_off_failed")
	}
	return written, nil
}

func (f *FlowStore) moveAlert(ctx context.Context, req flowSave, alert flow.AlertKey) (FlowResult, error) {
	userID, input, target := req.userID, req.input, req.target
	row, err := f.alertsRow(ctx, userID)
	if err != nil {
		return FlowResult{}, err
	}
	if flowStale(input, flowToken(flowAlertStateOf(alert, row).configured)) {
		return flowConflict, nil
	}
	report := flowAlertReport(alert)
	if !input.ConfirmUpgrade {
		return FlowResult{Reason: "needs_upgrade", Upgrade: report}, nil
	}
	if target.Layer == "command" {
		req.input = flowAsNew(input)
		req.move = &commandsrpc.MoveRequest{Change: commandsrpc.ModuleChange{Alert: flowEnableKey(alert), ModuleRevision: flowModuleRev(row)}}
		return f.moveAlertToSimple(ctx, req, report)
	}
	if target.Layer != "automation" {
		return f.moveAlertToSimple(ctx, req, report)
	}
	req.upgrade = &AlertUpgradeInput{Name: input.Name, Enabled: input.Enabled, Preview: input.Preview, EnableKey: flowEnableKey(alert), ExpectedModuleRev: flowModuleRev(row)}
	written, err := f.writeAutomation(ctx, req, flowRowRef{})
	written.Upgrade = report
	return written, err
}

func (f *FlowStore) saveNew(ctx context.Context, req flowSave, droppingCommand string) (FlowResult, error) {
	switch req.target.Layer {
	case "command":
		return f.writeCommand(ctx, req, "")
	case "alert":
		return f.writeAlert(ctx, req)
	}
	return f.writeAutomation(ctx, req, flowRowRef{dropping: droppingCommand})
}

func flowKeepsAlert(ref flow.FlowRef, target flow.FlowLayer) bool {
	return target.Layer == "alert" && target.Alert == ref.Alert
}

func (f *FlowStore) route(ctx context.Context, req flowSave) (FlowResult, error) {
	ref, target := req.input.Ref, req.target
	switch {
	case ref == nil:
		return f.saveNew(ctx, req, "")
	case ref.Layer == "automation":
		return f.saveAutomationRow(ctx, req, ref.ID)
	case ref.Layer == "command" && target.Layer == "command":
		return f.writeCommand(ctx, req, ref.Name)
	case ref.Layer == "command":
		return f.moveCommand(ctx, req, ref.Name)
	case flowKeepsAlert(*ref, target):
		return f.writeAlert(ctx, req)
	}
	return f.moveAlert(ctx, req, ref.Alert)
}

func (f *FlowStore) Save(ctx context.Context, userID string, input SaveFlowInput) FlowResult {
	issues := domain.Validate(input.Definition)
	if input.Enabled {
		gaps, err := GapsBeforeSync(input.Definition)
		if err != nil {
			return flowFailed(err)
		}
		issues = append(issues, gaps...)
	}
	if len(issues) > 0 {
		return flowRefuse("invalid", issues...)
	}
	return flowOutcome(f.route(ctx, flowSave{userID: userID, input: input, target: flow.ClassifyFlow(input.Definition)}))
}
