// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"slices"
	"strconv"
	"strings"

	domain "ItsBagelBot/internal/domain/automation"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	commandsrpc "ItsBagelBot/internal/domain/rpc/commands"
	"ItsBagelBot/internal/domain/rpc/projection"
	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/tmpl"
)

const (
	flowAlertsModule    = catalog.ModAlerts
	flowAutomationsMod  = catalog.ModAutomations
	flowSubRepeatGuardH = 0.25
)

func flowUsesToken(text string) bool { return tmpl.HasPlain(text, "count", "uses") }

type StoredFlow struct {
	Ref        flow.FlowRef
	Name       string
	Enabled    bool
	Revision   string
	Definition domain.Definition
	Restricted bool
}

type FlowSummary struct {
	Ref      flow.FlowRef
	Name     string
	Enabled  bool
	Revision string
	Preview  string
}

type SaveFlowInput struct {
	Ref            *flow.FlowRef
	Name           string
	Enabled        bool
	Definition     domain.Definition
	Preview        string
	ExpectedRev    string
	HasExpectedRev bool
	ConfirmUpgrade bool
	Imported       bool
}

type FlowCommandUpgrade struct {
	From             string `json:"from"`
	Uses             int64  `json:"uses"`
	UsesTokenInReply bool   `json:"usesTokenInReply"`
	StreamOnlineOnly bool   `json:"streamOnlineOnly"`
	AllowedUserID    string `json:"allowedUserId"`
	BumpCounter      string `json:"bumpCounter"`
}

type FlowAlertUpgrade struct {
	From                   string        `json:"from"`
	Alert                  flow.AlertKey `json:"alert"`
	RepeatGuardWindowHours float64       `json:"repeatGuardWindowHours"`
	ResubsNoLongerCovered  bool          `json:"resubsNoLongerCovered"`
}

type FlowResult struct {
	Reason   string
	Flow     StoredFlow
	Upgrade  any
	Warnings []string
	Issues   []domain.Issue
	Error    string
	Enabled  bool
	Revision string
}

func (r FlowResult) OK() bool { return r.Reason == "" }

func flowOK(stored StoredFlow, warnings []string) FlowResult {
	return FlowResult{Flow: stored, Warnings: warnings}
}

func flowRefuse(reason string, issues ...domain.Issue) FlowResult {
	return FlowResult{Reason: reason, Issues: issues}
}

func flowFailed(err error) FlowResult { return FlowResult{Reason: "failed", Error: err.Error()} }

var (
	flowConflict      = flowRefuse("conflict")
	flowCommandExists = flowRefuse("conflict", domain.Issue{Path: "trigger.params.name", Code: "command_exists"})
	flowAlertExists   = flowRefuse("conflict", domain.Issue{Path: "trigger", Code: "alert_exists"})
	flowLeftExists    = flowRefuse("conflict", domain.Issue{Path: "left_command", Code: "command_exists"})
	flowToggleStale   = FlowResult{Reason: "conflict"}
	flowToggleMissing = FlowResult{Reason: "not_found"}
)

type FlowStore struct {
	s *Services
	p flowBackend
}

func NewFlowStore(s *Services) *FlowStore { return &FlowStore{s: s, p: flowBackend{s}} }

func flowToken(parts []any) string {
	raw, _ := codec.Marshal(parts)
	sum := sha256.Sum256(raw)
	return base64.RawURLEncoding.EncodeToString(sum[:])[:16]
}

func flowPermOf(row projection.CommandView) string {
	if row.Perm == "" {
		return string(catalog.PermEveryone)
	}
	return row.Perm
}

func flowCommandToken(row projection.CommandView) string {
	aliases := row.Aliases
	if aliases == nil {
		aliases = []string{}
	}
	return flowToken([]any{row.CommandID, row.Revision, row.Name, aliases, row.Response, row.IsActive, row.StreamOnlineOnly, flowPermOf(row), row.Cooldown, row.UserCooldown, row.AllowedUserID, row.BumpCounter})
}

func flowSimpleCommand(row projection.CommandView) flow.SimpleCommand {
	aliases := row.Aliases
	if aliases == nil {
		aliases = []string{}
	}
	return flow.SimpleCommand{Name: row.Name, Aliases: aliases, Response: row.Response, Perm: flowPermOf(row), Cooldown: int(row.Cooldown), UserCooldown: int(row.UserCooldown)}
}

func flowCommandFlow(row projection.CommandView) StoredFlow {
	return StoredFlow{
		Ref: flow.FlowRef{Layer: "command", Name: row.Name}, Name: "!" + row.Name, Enabled: row.IsActive,
		Revision: flowCommandToken(row), Definition: flow.CommandDefinition(flowSimpleCommand(row)), Restricted: row.AllowedUserID != "",
	}
}

func flowAutomationFlow(row domain.Automation) StoredFlow {
	return StoredFlow{Ref: flow.FlowRef{Layer: "automation", ID: row.ID}, Name: row.Name, Enabled: row.Enabled, Revision: strconv.FormatInt(row.Revision, 10), Definition: row.Definition}
}

func flowDrawable(row projection.CommandView) bool {
	return row.Response != ""
}

func flowDrawableRow(row *projection.CommandView) bool { return row != nil && flowDrawable(*row) }

func (f *FlowStore) List(ctx context.Context, userID string) ([]StoredFlow, error) {
	var (
		automations []domain.Automation
		commands    []projection.CommandView
		alerts      *projection.ModuleView
	)
	err := inParallel(
		func() (err error) { automations, err = f.s.AutomationList(ctx, userID); return },
		func() (err error) { commands, err = f.p.FlowCommands(ctx, userID); return },
		func() (err error) { alerts, err = f.alertsRow(ctx, userID); return },
	)
	if err != nil {
		return nil, err
	}
	out := []StoredFlow{}
	for _, row := range automations {
		out = append(out, flowAutomationFlow(row))
	}
	for _, row := range commands {
		if flowDrawable(row) {
			out = append(out, flowCommandFlow(row))
		}
	}
	for _, alert := range flow.AlertKeys() {
		out = append(out, flowAlertFlow(alert, alerts))
	}
	return out, nil
}

func (f *FlowStore) Summaries(ctx context.Context, userID string) ([]FlowSummary, error) {
	rows, err := f.s.AutomationSummaries(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]FlowSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, FlowSummary{Ref: flow.FlowRef{Layer: "automation", ID: row.ID}, Name: row.Name, Enabled: row.Enabled, Revision: strconv.FormatInt(row.Revision, 10), Preview: row.Preview})
	}
	return out, nil
}

func (f *FlowStore) commandNamed(ctx context.Context, userID, name string) (*projection.CommandView, error) {
	rows, err := f.p.FlowCommands(ctx, userID)
	if err != nil {
		return nil, err
	}
	return flowCommandIn(rows, name), nil
}

func flowCommandIn(rows []projection.CommandView, name string) *projection.CommandView {
	for i := range rows {
		if rows[i].Name == name {
			row := rows[i]
			return &row
		}
	}
	return nil
}

func (f *FlowStore) Load(ctx context.Context, userID string, ref flow.FlowRef) (*StoredFlow, error) {
	switch ref.Layer {
	case "automation":
		row, err := f.s.AutomationGet(ctx, userID, ref.ID)
		if err != nil || row == nil {
			return nil, err
		}
		stored := flowAutomationFlow(*row)
		return &stored, nil
	case "alert":
		module, err := f.alertsRow(ctx, userID)
		if err != nil {
			return nil, err
		}
		stored := flowAlertFlow(ref.Alert, module)
		return &stored, nil
	}
	row, err := f.commandNamed(ctx, userID, ref.Name)
	if err != nil || !flowDrawableRow(row) {
		return nil, err
	}
	stored := flowCommandFlow(*row)
	return &stored, nil
}

func flowStale(input SaveFlowInput, current string) bool {
	return input.HasExpectedRev && input.ExpectedRev != current
}

func flowUsesTokenRefusal(definition domain.Definition) *FlowResult {
	raw, _ := codec.Marshal(definition.Actions)
	if !flowUsesToken(string(raw)) {
		return nil
	}
	refused := flowRefuse("invalid", domain.Issue{Path: "actions", Code: "uses_token"})
	return &refused
}

func flowCommandInputOf(command flow.SimpleCommand, enabled bool, current *projection.CommandView) CommandInput {
	in := CommandInput{Name: command.Name, Aliases: command.Aliases, Response: command.Response, IsActive: enabled, Perm: command.Perm, Cooldown: uint(command.Cooldown), UserCooldown: uint(command.UserCooldown)}
	if current != nil {
		in.ExpectedID, in.ExpectedRev = current.CommandID, current.Revision
		in.StreamOnlineOnly, in.AllowedUserID, in.BumpCounter = current.StreamOnlineOnly, current.AllowedUserID, current.BumpCounter
	}
	return in
}

func flowNamesOf(row projection.CommandView) []string {
	return append([]string{row.Name}, row.Aliases...)
}

func flowCommandNameTaken(rows []projection.CommandView, command flow.SimpleCommand, previousName string) bool {
	taken := flowTakenNames(rows, previousName, strings.ToLower)
	return slices.ContainsFunc(append([]string{command.Name}, command.Aliases...), func(name string) bool {
		return taken[strings.ToLower(name)]
	})
}

func flowTakenNames(rows []projection.CommandView, except string, normalize func(string) string) map[string]bool {
	taken := map[string]bool{}
	for _, row := range rows {
		if row.Name == except {
			continue
		}
		for _, name := range flowNamesOf(row) {
			taken[normalize(name)] = true
		}
	}
	return taken
}

func (f *FlowStore) sweepMisplaced(ctx context.Context, userID string, belongsHere func(flow.FlowLayer) bool) ([]string, error) {
	rows, err := f.s.AutomationList(ctx, userID)
	if err != nil {
		return nil, err
	}
	allDeleted := true
	for _, row := range rows {
		if belongsHere(flow.ClassifyFlow(row.Definition)) && !f.rowDeleted(ctx, userID, row.ID) {
			allDeleted = false
		}
	}
	if allDeleted {
		return []string{}, nil
	}
	return []string{"automation_delete_failed"}, nil
}

func (f *FlowStore) rowDeleted(ctx context.Context, userID, id string) bool {
	deleted, err := f.s.AutomationDelete(ctx, userID, id)
	return err == nil && deleted
}

func flowSameCommand(name string) func(flow.FlowLayer) bool {
	return func(layer flow.FlowLayer) bool {
		return layer.Layer == "command" && strings.EqualFold(layer.Command.Name, name)
	}
}

func flowSameAlert(alert flow.AlertKey) func(flow.FlowLayer) bool {
	return func(layer flow.FlowLayer) bool { return layer.Layer == "alert" && layer.Alert == alert }
}

func (f *FlowStore) timeLeftTaken(ctx context.Context, userID string, command flow.SimpleCommand) (bool, error) {
	names, err := f.s.AutomationTimeLeftNames(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, name := range append([]string{command.Name}, command.Aliases...) {
		if names[domain.NormalizeCommandName(name)] {
			return true, nil
		}
	}
	return false, nil
}

type flowSave struct {
	move    *commandsrpc.MoveRequest
	upgrade *AlertUpgradeInput
	userID  string
	input   SaveFlowInput
	target  flow.FlowLayer
}

func flowCommandRefusal(rows []projection.CommandView, req flowSave, previousName string) (*projection.CommandView, *FlowResult) {
	var current *projection.CommandView
	if previousName != "" {
		if current = flowCommandIn(rows, previousName); current == nil {
			missing := flowRefuse("not_found")
			return nil, &missing
		}
	}
	if current != nil && flowStale(req.input, flowCommandToken(*current)) {
		return current, &flowConflict
	}
	if flowCommandNameTaken(rows, req.target.Command, previousName) {
		return current, &flowCommandExists
	}
	return current, nil
}

func (f *FlowStore) writeCommand(ctx context.Context, req flowSave, previousName string) (FlowResult, error) {
	userID, input, command := req.userID, req.input, req.target.Command
	rows, err := f.p.FlowCommands(ctx, userID)
	if err != nil {
		return FlowResult{}, err
	}
	current, refusal := flowCommandRefusal(rows, req, previousName)
	if refusal != nil {
		return *refusal, nil
	}
	if taken, err := f.timeLeftTaken(ctx, userID, command); err != nil || taken {
		return flowCommandExists, err
	}
	saved := flowCommandInputOf(command, input.Enabled, current)
	if req.move != nil {
		req.move.Command = upsertRequest(userID, saved, "")
		return f.convertCommand(ctx, req, nil)
	}
	view, err := f.p.FlowCommandUpsert(ctx, userID, saved, previousName)
	if err != nil {
		return FlowResult{}, err
	}
	warnings, err := f.sweepMisplaced(ctx, userID, flowSameCommand(command.Name))
	return flowOK(flowCommandFlow(view), warnings), err
}

func derefFlow(r *FlowResult) FlowResult {
	if r == nil {
		return FlowResult{}
	}
	return *r
}

func flowConflictOr(conflict bool) FlowResult {
	if conflict {
		return flowConflict
	}
	return FlowResult{}
}

func flowFailureText(text string, code domainrpc.Code, fallback string) string {
	return cmp.Or(text, string(code), fallback)
}

func flowUpsertFailure(w AutomationWrite) FlowResult {
	if w.Conflict {
		return flowRefuse("conflict", w.Issues...)
	}
	if len(w.Issues) > 0 {
		return flowRefuse("invalid", w.Issues...)
	}
	return FlowResult{Reason: "failed", Error: flowFailureText(w.Error, w.Code, "save failed")}
}

func (f *FlowStore) automationWarnings(ctx context.Context, userID string, definition domain.Definition, dropping string) ([]string, error) {
	commands, err := f.p.FlowCommands(ctx, userID)
	if err != nil {
		return nil, err
	}
	names := domain.TriggerCommandNames(definition)
	for _, row := range commands {
		if row.Name != dropping && slices.Contains(names, strings.ToLower(row.Name)) {
			return []string{"shadowed_by_command"}, nil
		}
	}
	return []string{}, nil
}

func (f *FlowStore) turnOnAutomations(ctx context.Context, userID string) error {
	modules, err := f.p.FlowModules(ctx, userID)
	if err != nil {
		return err
	}
	for _, row := range modules {
		if row.Name == flowAutomationsMod && row.IsEnabled {
			return nil
		}
	}
	return f.p.FlowModuleSetEnabled(ctx, userID, flowAutomationsMod, true)
}

func flowBuiltinNames() []string {
	names := []string{}
	for _, def := range catalog.BuiltinCommands() {
		names = append(names, def.ID)
		names = append(names, def.Aliases...)
	}
	return names
}

func (f *FlowStore) leftCommandRefusal(ctx context.Context, userID string, definition domain.Definition, dropping string) (*FlowResult, error) {
	wanted := domain.LeftCommandNames(definition)
	if len(wanted) == 0 {
		return nil, nil
	}
	rows, err := f.p.FlowCommands(ctx, userID)
	if err != nil {
		return nil, err
	}
	taken := flowTakenNames(rows, dropping, domain.NormalizeCommandName)
	for _, name := range flowBuiltinNames() {
		taken[domain.NormalizeCommandName(name)] = true
	}
	if slices.ContainsFunc(wanted, func(name string) bool { return taken[domain.NormalizeCommandName(name)] }) {
		return &flowLeftExists, nil
	}
	return nil, nil
}

type flowRowRef struct{ id, dropping string }

func (f *FlowStore) channelIssues(ctx context.Context, userID string, draft domain.Automation) ([]domain.Issue, error) {
	if issues := domain.ValidateName(draft.Name); len(issues) > 0 {
		return issues, nil
	}
	stored, err := f.s.loadAutomations(ctx, userID)
	if err != nil {
		return nil, err
	}
	return domain.ChannelIssues(draft, stored), nil
}

func (f *FlowStore) rewardRecipeRefusal(ctx context.Context, req flowSave, id string) (*FlowResult, error) {
	draft := domain.Automation{ID: id, Name: req.input.Name, Definition: req.input.Definition}
	if _, managed := ManagedRewardOf(draft.Definition); !managed {
		return nil, nil
	}
	issues, err := f.channelIssues(ctx, req.userID, draft)
	if err != nil || len(issues) == 0 {
		return nil, err
	}
	refused := flowUpsertFailure(AutomationWrite{Conflict: domain.IsNamingConflict(issues), Issues: issues})
	return &refused, nil
}

func (f *FlowStore) recipeRefusal(ctx context.Context, req flowSave, row flowRowRef) (*FlowResult, error) {
	if refusal := flowUsesTokenRefusal(req.input.Definition); refusal != nil {
		return refusal, nil
	}
	refusal, err := f.leftCommandRefusal(ctx, req.userID, req.input.Definition, row.dropping)
	if refusal != nil || err != nil {
		return refusal, err
	}
	return f.rewardRecipeRefusal(ctx, req, row.id)
}

func (f *FlowStore) writeAutomation(ctx context.Context, req flowSave, row flowRowRef) (FlowResult, error) {
	userID, input := req.userID, req.input
	refusal, err := f.recipeRefusal(ctx, req, row)
	if refusal != nil || err != nil {
		return derefFlow(refusal), err
	}
	synced, err := f.s.SyncReward(ctx, RewardOwner{UserID: userID, RecipeID: row.id}, input.Definition, input.Enabled)
	if input.Imported && synced.titleInUse {
		return f.upsertAutomation(ctx, req, row, input.Definition)
	}
	if err != nil || synced.Failure != "" {
		return FlowResult{Reason: "failed", Error: synced.Failure}, err
	}
	result, err := f.upsertAutomation(ctx, req, row, synced.Definition)
	result.Warnings = append(result.Warnings, synced.Warnings...)
	return result, err
}

func flowAutomationRevision(input SaveFlowInput, id string) *int64 {
	if id == "" {
		return nil
	}
	return flowRevisionOf(input)
}

func (f *FlowStore) storeAutomation(ctx context.Context, req flowSave, input AutomationInput) (AutomationWrite, error) {
	if req.upgrade == nil {
		return f.s.AutomationUpsert(ctx, req.userID, input)
	}
	req.upgrade.Definition = input.Definition
	return f.s.AutomationUpgradeAlert(ctx, req.userID, *req.upgrade)
}

func (f *FlowStore) upsertAutomation(ctx context.Context, req flowSave, row flowRowRef, definition domain.Definition) (FlowResult, error) {
	userID, input, dropping := req.userID, req.input, row.dropping
	if req.move != nil {
		return f.moveToRecipe(ctx, req, definition)
	}
	written, err := f.storeAutomation(ctx, req, AutomationInput{ID: row.id, Name: input.Name, Enabled: input.Enabled, Definition: definition, Preview: input.Preview, ExpectedRevision: flowAutomationRevision(input, row.id)})
	if err != nil {
		return FlowResult{}, err
	}
	if !written.OK {
		return flowUpsertFailure(written), nil
	}
	if input.Enabled {
		if err := f.turnOnAutomations(ctx, userID); err != nil {
			return FlowResult{}, err
		}
	}
	warnings, err := f.automationWarnings(ctx, userID, definition, dropping)
	return flowOK(flowAutomationFlow(written.Automation), warnings), err
}
