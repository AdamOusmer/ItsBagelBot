// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"slices"

	domain "ItsBagelBot/internal/domain/automation"
	"ItsBagelBot/internal/domain/rpc/projection"
	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
)

func flowReplyOf(alert flow.AlertKey) (catalog.Reply, bool) {
	module, ok := catalog.Module(flowAlertsModule)
	if !ok {
		return catalog.Reply{}, false
	}
	for _, reply := range module.Replies {
		if reply.Key == string(alert) {
			return reply, true
		}
	}
	return catalog.Reply{}, false
}

func flowEnableKey(alert flow.AlertKey) string  { return string(alert) + "Enabled" }
func flowMessageKey(alert flow.AlertKey) string { return string(alert) + "Message" }

type flowAlertState struct {
	on         bool
	customized bool
	message    string
	configured []any
}

func (s flowAlertState) claimed() bool { return s.on || s.customized }

func flowConfigs(row *projection.ModuleView) map[string]any {
	configs := map[string]any{}
	if row != nil && len(row.Configs) > 0 {
		_ = codec.Unmarshal(row.Configs, &configs)
	}
	return configs
}

func flowAlertStateOf(alert flow.AlertKey, row *projection.ModuleView) flowAlertState {
	configs := flowConfigs(row)
	flag := configs[flowEnableKey(alert)]
	stored, isText := configs[flowMessageKey(alert)].(string)
	customized := isText && stored != ""
	reply, _ := flowReplyOf(alert)
	line := reply.DefaultMessage
	if customized {
		line = stored
	}
	moduleOn := flowModuleOn(row)
	return flowAlertState{on: moduleOn && flag != "off", customized: customized, message: flow.PlainAlertLine(line), configured: []any{moduleOn, flag, configs[flowMessageKey(alert)]}}
}

func flowAlertFlow(alert flow.AlertKey, row *projection.ModuleView) StoredFlow {
	state := flowAlertStateOf(alert, row)
	reply, _ := flowReplyOf(alert)
	name := reply.Label
	if name == "" {
		name = string(alert)
	}
	return StoredFlow{Ref: flow.FlowRef{Layer: "alert", Alert: alert}, Name: name, Enabled: state.on, Revision: flowToken(state.configured), Definition: flow.AlertDefinition(alert, state.message)}
}

func (f *FlowStore) alertsRow(ctx context.Context, userID string) (*projection.ModuleView, error) {
	rows, err := f.p.FlowModulesForEditing(ctx, userID)
	if err != nil {
		return nil, err
	}
	row, found := moduleRow(rows, flowAlertsModule)
	if !found {
		return nil, nil
	}
	return &row, nil
}

func flowAlertLineTaken(state flowAlertState, message string, enabled bool) bool {
	changes := state.message != message
	if state.customized && changes {
		return true
	}
	if !state.on {
		return false
	}
	return changes || !enabled
}

func flowRowHoldsAlert(rows []domain.Automation, alert flow.AlertKey) bool {
	sameAlert := flowSameAlert(alert)
	return slices.ContainsFunc(rows, func(row domain.Automation) bool {
		return sameAlert(flow.ClassifyFlow(row.Definition))
	})
}

type flowAlertClaim struct {
	alert    flow.AlertKey
	message  string
	enabled  bool
	row      *projection.ModuleView
	exceptID string
}

func (f *FlowStore) alertRefusal(ctx context.Context, userID string, claim flowAlertClaim) (*FlowResult, error) {
	all, err := f.s.AutomationList(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows := slices.DeleteFunc(slices.Clone(all), func(other domain.Automation) bool { return other.ID == claim.exceptID })
	if flowAlertLineTaken(flowAlertStateOf(claim.alert, claim.row), claim.message, claim.enabled) || flowRowHoldsAlert(rows, claim.alert) {
		return &flowAlertExists, nil
	}
	return nil, nil
}

func (f *FlowStore) TakenAlerts(ctx context.Context, userID string) ([]string, error) {
	var (
		row  *projection.ModuleView
		rows []domain.Automation
	)
	err := inParallel(
		func() (err error) { row, err = f.alertsRow(ctx, userID); return },
		func() (err error) { rows, err = f.s.AutomationList(ctx, userID); return },
	)
	if err != nil {
		return nil, err
	}
	taken := []string{}
	for _, alert := range flow.AlertKeys {
		state := flowAlertStateOf(alert, row)
		if state.claimed() || flowRowHoldsAlert(rows, alert) {
			taken = append(taken, string(alert))
		}
	}
	return taken, nil
}

func flowKeepsModuleOn(enabled bool, row *projection.ModuleView) bool {
	return enabled || flowModuleOn(row)
}

func flowModuleOn(row *projection.ModuleView) bool { return row != nil && row.IsEnabled }

func flowAlertSwitch(alert flow.AlertKey, enabled bool) map[string]any {
	value := "off"
	if enabled {
		value = "on"
	}
	return map[string]any{flowEnableKey(alert): value}
}

func flowAlertWarnings(enabled bool, row *projection.ModuleView) []string {
	if enabled && !flowModuleOn(row) {
		return []string{"alerts_module_turned_on"}
	}
	return []string{}
}

func flowModuleRev(row *projection.ModuleView) int {
	if row == nil {
		return 0
	}
	return row.Revision
}

func flowAlertsPatch(userID string, enabled bool, partial map[string]any, row *projection.ModuleView) ModulePatch {
	rev := flowModuleRev(row)
	return ModulePatch{UserID: userID, Name: flowAlertsModule, IsEnabled: flowKeepsModuleOn(enabled, row), Partial: partial, ExpectedRev: &rev}
}

func (f *FlowStore) alertWriteRefusal(ctx context.Context, req flowSave, row *projection.ModuleView) (*FlowResult, error) {
	alert := req.target.Alert
	if flowStale(req.input, flowToken(flowAlertStateOf(alert, row).configured)) {
		return &flowConflict, nil
	}
	if req.input.Ref != nil {
		return nil, nil
	}
	return f.alertRefusal(ctx, req.userID, flowAlertClaim{alert: alert, message: req.target.Message, enabled: req.input.Enabled, row: row})
}

func (f *FlowStore) writeAlert(ctx context.Context, req flowSave) (FlowResult, error) {
	userID, input, alert, message := req.userID, req.input, req.target.Alert, req.target.Message
	row, err := f.alertsRow(ctx, userID)
	if err != nil {
		return FlowResult{}, err
	}
	if refusal, err := f.alertWriteRefusal(ctx, req, row); refusal != nil || err != nil {
		return derefFlow(refusal), err
	}
	if req.move != nil {
		req.move.Change.Alert, req.move.Change.Message = flowEnableKey(alert), message
		req.move.Change.ModuleRevision = flowModuleRev(row)
		return f.convertCommand(ctx, req, flowAlertWarnings(input.Enabled, row))
	}
	partial := flowAlertSwitch(alert, input.Enabled)
	partial[flowMessageKey(alert)] = message
	conflict, err := f.p.FlowModulePatch(ctx, flowAlertsPatch(userID, input.Enabled, partial, row))
	if err != nil || conflict {
		return flowConflictOr(conflict), err
	}
	loaded, err := f.Load(ctx, userID, flow.FlowRef{Layer: "alert", Alert: alert})
	if err != nil {
		return FlowResult{}, err
	}
	swept, err := f.sweepMisplaced(ctx, userID, flowSameAlert(alert))
	return flowOK(*loaded, append(flowAlertWarnings(input.Enabled, row), swept...)), err
}
