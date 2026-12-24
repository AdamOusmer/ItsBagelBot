// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"sync"

	"go.laravel.com/rate"
	"go.laravel.com/web"
	"go.uber.org/zap"

	domain "ItsBagelBot/internal/domain/automation"
	contract "ItsBagelBot/internal/domain/rpc/projection"
	flow "ItsBagelBot/pkg/automation"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/services"
)

const (
	shareAudit     = "automations"
	shareUnavail   = "Could not update. Try again in a moment."
	shareTooLarge  = "That recipe file is too large."
	shareRateLimit = "Too many import attempts. Wait a minute and try again."
	sharePerMinute = 10
)

func (a actor) shareDenial(limiter string) *web.Response {
	if denied := a.deniedFail(); denied != nil {
		return denied
	}
	key := limiter + ":" + shareAudit + ":" + a.uid
	_, err := rate.Attempt(a.ctx(), key, rate.PerMinute(sharePerMinute))
	var limited *rate.TooManyAttemptsError
	switch {
	case errors.As(err, &limited):
		return forms.Fail(a.r, http.StatusTooManyRequests, map[string]any{"ok": false, "code": "rate_limited", "error": a.tr(shareRateLimit)})
	case err != nil:
		return a.shareFailure("rate", err)
	}
	return nil
}

func (a actor) shareFailure(op string, err error) *web.Response {
	a.svc.Log.Error("[flow-share] "+op+" failed", zap.Error(err))
	return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "error": a.tr(shareUnavail)})
}

func (a actor) invalidInput() *web.Response {
	return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "error": a.tr("Invalid input.")})
}

func importContext(stored []services.StoredFlow, commandNames []string, alerts []string) flow.FlowImportContext {
	var names, commands []string
	count := 0
	for _, row := range stored {
		if row.Ref.Layer != "automation" {
			continue
		}
		count++
		names = append(names, row.Name)
		commands = append(commands, domain.TriggerCommandNames(row.Definition)...)
		commands = append(commands, domain.LeftCommandNames(row.Definition)...)
	}
	return flow.FlowImportContext{Count: count, Names: names, Commands: append(commandNames, commands...), Alerts: alerts}
}

func (a actor) loadImportContext() (flow.FlowImportContext, error) {
	store := services.NewFlowStore(a.svc)
	var stored []services.StoredFlow
	var rows []contract.CommandView
	var alerts []string
	var storedErr, rowsErr, alertsErr error
	var wg sync.WaitGroup
	wg.Go(func() { stored, storedErr = store.List(a.ctx(), a.uid) })
	wg.Go(func() { rows, rowsErr = a.svc.ListCommands(a.ctx(), a.uid) })
	wg.Go(func() { alerts, alertsErr = store.TakenAlerts(a.ctx(), a.uid) })
	wg.Wait()
	if err := errors.Join(storedErr, rowsErr, alertsErr); err != nil {
		return flow.FlowImportContext{}, err
	}
	var commandNames []string
	for _, row := range rows {
		commandNames = append(commandNames, row.Name)
		commandNames = append(commandNames, row.Aliases...)
	}
	return importContext(stored, commandNames, alerts), nil
}

func exportRow(stored services.StoredFlow) flow.FlowExportRow {
	row := flow.FlowExportRow{Name: stored.Name, Definition: stored.Definition, Restricted: stored.Restricted}
	if stored.Ref.Layer == "automation" {
		row.ID = stored.Ref.ID
	}
	return row
}

func validFlowCount(n int) bool { return n > 0 && n <= flow.MaxFlowsPerFile }

func (a actor) exportFlows() *web.Response {
	if denied := a.shareDenial("flowexport"); denied != nil {
		return denied
	}
	form, err := forms.ReadForm(a.r)
	if err != nil {
		return a.invalidInput()
	}
	keys := map[string]bool{}
	for _, key := range form.All("flow") {
		keys[key] = true
	}
	if !validFlowCount(len(keys)) {
		return a.invalidInput()
	}
	stored, err := services.NewFlowStore(a.svc).List(a.ctx(), a.uid)
	if err != nil {
		return a.shareFailure("export", err)
	}
	var rows []flow.FlowExportRow
	for _, row := range stored {
		if keys[flow.FlowKey(row.Ref)] {
			rows = append(rows, exportRow(row))
		}
	}
	exported := flow.ExportFlows(rows)
	a.svc.AuditImpersonation(a.ctx(), a.cur, shareAudit+":flow_export", strconv.Itoa(len(exported.File.Flows)))
	return forms.Ok(a.r, exportReply(exported, len(keys)-len(rows)))
}

func exportReply(exported flow.FlowExport, missing int) map[string]any {
	needSetup := 0
	scrubbed := []map[string]any{}
	failed := []string{}
	for _, row := range exported.Report {
		if hasSetup(row) {
			needSetup++
		}
		if len(row.Scrubbed) > 0 {
			scrubbed = append(scrubbed, map[string]any{"name": row.Name, "notes": row.Scrubbed})
		}
		if len(row.Issues) > 0 {
			failed = append(failed, row.Name)
		}
	}
	return map[string]any{
		"ok": true, "file": flow.SerializeFlowFile(exported.File), "exported": len(exported.File.Flows),
		"needSetup": needSetup, "missing": missing, "scrubbed": scrubbed, "failed": failed,
	}
}

func hasSetup(row flow.FlowExportReport) bool {
	for _, note := range row.Setup {
		if flow.NeedsSetup(note) {
			return true
		}
	}
	return false
}

type importForm struct {
	File  *web.Upload `json:"file"`
	Index any         `json:"index"`
}

type sharedFile struct {
	text    string
	indexes []int
}

func hasUpload(file *web.Upload) bool { return file != nil && file.Size != 0 }

func (a actor) readFile() (sharedFile, *web.Response) {
	form, err := a.r.Bind[importForm]()
	if err != nil || !hasUpload(form.File) {
		return sharedFile{}, forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "error": a.tr("Could not read that file.")})
	}
	if form.File.Size > flow.MaxFlowFileBytes {
		return sharedFile{}, forms.Fail(a.r, http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "code": "file_too_large", "error": a.tr(shareTooLarge)})
	}
	handle, err := form.File.Open()
	if err != nil {
		return sharedFile{}, a.invalidInput()
	}
	defer handle.Close()
	body, err := io.ReadAll(handle)
	if err != nil {
		return sharedFile{}, a.invalidInput()
	}
	return sharedFile{text: string(body), indexes: selection(forms.Form{"index": form.Index}.All("index"))}, nil
}

func validIndex(index int) bool { return index >= 0 && index < flow.MaxFlowsPerFile }

func parseSelectionIndex(value string) (int, bool) {
	number, ok := forms.JSNumber(value)
	if !ok || !kit.IsSafeWhole(number) {
		return 0, false
	}
	index := int(number)
	return index, validIndex(index)
}

func selection(values []string) []int {
	picked := []int{}
	for _, value := range values {
		if index, ok := parseSelectionIndex(value); ok {
			picked = append(picked, index)
		}
	}
	return picked
}

func (a actor) fileRefusal(issues []domain.Issue) *web.Response {
	return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "code": "invalid_file", "issues": issues})
}

func (a actor) previewImport() *web.Response {
	if denied := a.shareDenial("flowimport"); denied != nil {
		return denied
	}
	file, refusal := a.readFile()
	if refusal != nil {
		return refusal
	}
	context, err := a.loadImportContext()
	if err != nil {
		return a.shareFailure("preview", err)
	}
	plan := flow.PlanFlowImport(file.text, context, nil)
	if !plan.OK {
		return a.fileRefusal(plan.Issues)
	}
	views := make([]flow.FlowImportEntryView, 0, len(plan.Entries))
	for _, entry := range plan.Entries {
		views = append(views, flow.FlowImportView(entry))
	}
	return forms.Ok(a.r, map[string]any{"ok": true, "entries": views, "slots": plan.Slots})
}

func writeRefusal(result services.FlowResult) []domain.Issue {
	if len(result.Issues) > 0 {
		return result.Issues
	}
	code := "write_failed"
	if result.Reason == "conflict" {
		code = "duplicate"
	}
	return []domain.Issue{{Path: "", Code: code}}
}

func (a actor) writeFlow(input flow.FlowWrite) flow.FlowWriteResult {
	save := services.SaveFlowInput{Name: input.Name, Definition: input.Definition, Preview: input.Preview, Imported: true}
	if input.ID != "" {
		save.Ref = &flow.FlowRef{Layer: "automation", ID: input.ID}
		save.ExpectedRev, save.HasExpectedRev = strconv.FormatInt(input.ExpectedRevision, 10), true
	}
	result := services.NewFlowStore(a.svc).Save(a.ctx(), a.uid, save)
	if !result.OK() {
		return flow.FlowWriteResult{Issues: writeRefusal(result)}
	}
	if result.Flow.Ref.Layer != "automation" {
		return flow.FlowWriteResult{OK: true}
	}
	revision, _ := strconv.ParseInt(result.Flow.Revision, 10, 64)
	return flow.FlowWriteResult{OK: true, ID: result.Flow.Ref.ID, Revision: revision}
}

func regeneratedPreview(definition domain.Definition, name string) string {
	drawn, issues := flow.DefinitionToFlow(definition, flow.FlowMeta{ID: "import", Name: name, Enabled: false})
	if len(issues) > 0 {
		return ""
	}
	return previewOf(drawn)
}

func (a actor) commitImport() *web.Response {
	if denied := a.shareDenial("flowimport"); denied != nil {
		return denied
	}
	file, refusal := a.readFile()
	if refusal != nil {
		return refusal
	}
	if len(file.indexes) == 0 {
		return forms.Fail(a.r, http.StatusBadRequest, map[string]any{"ok": false, "error": a.tr("Nothing selected to import.")})
	}
	context, err := a.loadImportContext()
	if err != nil {
		return a.shareFailure("commit", err)
	}
	plan := flow.PlanFlowImport(file.text, context, file.indexes)
	if !plan.OK {
		return a.fileRefusal(plan.Issues)
	}
	results := flow.CommitFlowImport(plan.Entries, flow.FlowCommitDeps{Write: a.writeFlow, Preview: regeneratedPreview})
	created := 0
	views := make([]flow.FlowImportResultView, 0, len(results))
	for _, result := range results {
		if result.Status == "created" {
			created++
		}
		views = append(views, flow.FlowResultView(result))
	}
	a.svc.AuditImpersonation(a.ctx(), a.cur, shareAudit+":flow_import", strconv.Itoa(created))
	return forms.Ok(a.r, map[string]any{"ok": true, "results": views})
}
