// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"cmp"
	"net/http"
	"strconv"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	domain "ItsBagelBot/internal/domain/automation"
	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/services"
)

const (
	newID            = "new"
	flowsUploadLimit = 32 << 20
)

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/automations", ShowList)
	r.Post("/automations", ListAction)
	r.Get("/automations/{id}", ShowEditor)
	r.Post("/automations/{id}", EditorAction)
	r.Get("/flows", ShowFlows)
	r.Post("/flows", FlowsAction).Limits(web.Limits{Uploads: flowsUploadLimit})
	r.Get("/flows/{id}", ShowFlowEditor)
	r.Post("/flows/{id}", FlowEditorAction)
}

func mutate(op, invalid string, run commands.ModuleMutation) func(*web.Request) *web.Response {
	action := commands.ModuleAction(catalog.ModAutomations, op, run, commands.ModuleActionOpts{Invalid: invalid})
	return func(r *web.Request) *web.Response {
		if a, ok := newActor(r); ok {
			if denied := a.deniedFail(); denied != nil {
				return denied
			}
		}
		return action(r)
	}
}

func refuse(code string, issues []domain.Issue, conflict bool) commands.ModuleOutcome {
	status := http.StatusBadRequest
	if conflict {
		status = http.StatusConflict
	}
	if issues == nil {
		issues = []domain.Issue{}
	}
	return commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{Status: status, Data: map[string]any{"ok": false, "code": code, "issues": issues, "conflict": conflict}}}
}

func upsertRefusal(w services.AutomationWrite) commands.ModuleOutcome {
	code := "failed"
	if w.Conflict {
		code = "conflict"
	} else if w.Code != "" {
		code = w.Code
	}
	return refuse(code, w.Issues, w.Conflict)
}

func parseRevision(raw string) *int64 {
	if raw == "" {
		return nil
	}
	number, ok := forms.JSNumber(raw)
	if !ok || !kit.IsSafeWhole(number) {
		return nil
	}
	revision := int64(number)
	return &revision
}

func automationRows(a actor) (map[string]any, error) {
	var enabled bool
	var rows []domain.Automation
	var enabledErr, rowsErr error
	var wg sync.WaitGroup
	wg.Go(func() {
		blob, err := a.svc.ReadModuleBlob(a.ctx(), a.uid, catalog.ModAutomations)
		enabled, enabledErr = blob.Enabled, err
	})
	wg.Go(func() { rows, rowsErr = a.svc.AutomationList(a.ctx(), a.uid) })
	wg.Wait()
	if enabledErr != nil {
		return nil, enabledErr
	}
	return map[string]any{"enabled": enabled, "automations": rows}, rowsErr
}

func ShowList(r *web.Request) *web.Response {
	return moduleLoad(r, "Automations", func(a actor) (inertia.Props, error) {
		props, err := automationRows(a)
		return props, err
	}, func() inertia.Props {
		return inertia.Props{"enabled": false, "automations": []domain.Automation{}}
	})
}

func toggleModule(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	enabled := call.Form.Checked("is_enabled")
	svc := services.From(call.Request.Context())
	_, err := svc.SetModuleEnabled(call.Request.Context(), call.UserID, catalog.ModAutomations, enabled)
	return commands.ModuleOutcome{Detail: strconv.FormatBool(enabled)}, err
}

func flipEnabled(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	id := call.Form.Text("id")
	if id == "" {
		return commands.ModuleOutcome{Invalid: true}, nil
	}
	svc := services.From(call.Request.Context())
	written, err := svc.AutomationSetEnabled(call.Request.Context(), call.UserID, services.AutomationToggle{ID: id, Enabled: call.Form.Checked("enabled"), ExpectedRevision: parseRevision(call.Form.Text("revision"))})
	if err != nil {
		return commands.ModuleOutcome{}, err
	}
	if written.OK {
		row := written.Automation
		return commands.ModuleOutcome{Detail: row.Name, Payload: map[string]any{"enabled": row.Enabled, "revision": row.Revision}}, nil
	}
	if written.Code == "not_found" {
		return refuse("not_found", nil, false), nil
	}
	return upsertRefusal(written), nil
}

func keyedAction(field string, act func(call commands.ModuleCall, key string) (string, error)) commands.ModuleMutation {
	return func(call commands.ModuleCall) (commands.ModuleOutcome, error) {
		key := call.Form.Text(field)
		if key == "" {
			return commands.ModuleOutcome{Invalid: true}, nil
		}
		refusal, err := act(call, key)
		if err != nil {
			return commands.ModuleOutcome{}, err
		}
		if refusal != "" {
			return refuse(refusal, nil, false), nil
		}
		return commands.ModuleOutcome{Detail: key}, nil
	}
}

var removeAutomation = keyedAction("id", func(call commands.ModuleCall, id string) (string, error) {
	ctx := call.Request.Context()
	deleted, err := services.From(ctx).AutomationDelete(ctx, call.UserID, id)
	if deleted {
		return "", err
	}
	return "not_found", err
})

var runAutomation = keyedAction("name", func(call commands.ModuleCall, name string) (string, error) {
	ctx := call.Request.Context()
	result, err := services.From(ctx).AutomationRunNow(ctx, call.UserID, name)
	if result.OK {
		return "", err
	}
	return cmp.Or(result.Code, "failed"), err
})

var listActions = map[string]func(*web.Request) *web.Response{
	"toggle":     mutate("toggle", "Invalid input.", toggleModule),
	"setEnabled": mutate("set_enabled", "Invalid input.", flipEnabled),
	"remove":     mutate("remove", "Missing automation id.", removeAutomation),
	"run":        mutate("run", "Missing automation name.", runAutomation),
}

func ListAction(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	run, ok := listActions[name]
	if !ok {
		return forms.UnknownAction(name)
	}
	return run(r)
}

func saveDraft(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	draft, ok := parseDraft(call.Form)
	if !ok {
		return commands.ModuleOutcome{Invalid: true}, nil
	}
	if flow.ClassifyFlow(draft.Definition).Layer != "automation" {
		return refuse("belongs_elsewhere", []domain.Issue{{Path: "definition", Code: "belongs_elsewhere"}}, false), nil
	}
	svc := services.From(call.Request.Context())
	written, err := svc.AutomationUpsert(call.Request.Context(), call.UserID, draft)
	if err != nil {
		return commands.ModuleOutcome{}, err
	}
	if !written.OK {
		return upsertRefusal(written), nil
	}
	row := written.Automation
	return commands.ModuleOutcome{Detail: row.Name, Payload: map[string]any{"ok": true, "id": row.ID, "revision": row.Revision}}, nil
}

func parseDraft(form forms.Form) (services.AutomationInput, bool) {
	definition, issues := domain.Parse([]byte(form.Text("definition")))
	if undecodable(issues) {
		return services.AutomationInput{}, false
	}
	return services.AutomationInput{ID: form.Text("id"), Name: form.Text("name"), Enabled: form.Checked("enabled"), Definition: definition, ExpectedRevision: parseRevision(form.Text("revision"))}, true
}

func undecodable(issues []domain.Issue) bool {
	return len(issues) == 1 && issues[0].Path == "" && decodeCode(issues[0].Code)
}

func decodeCode(code string) bool {
	return code == domain.CodeTooLong || code == domain.CodeInvalidJSON || code == domain.CodeUnknownField
}
