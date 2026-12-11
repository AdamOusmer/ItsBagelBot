// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"errors"
	"net/http"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"go.uber.org/zap"

	domain "ItsBagelBot/internal/domain/automation"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

func blankEditor(id string) inertia.Props {
	return inertia.Props{"id": id, "enabled": false, "automation": nil, "missing": false, "runs": []automationrpc.RunRecord{}, "others": []map[string]string{}}
}

func readEditor(a actor, id string) (inertia.Props, error) {
	creating := id == newID
	var enabled bool
	var automation *domain.Automation
	var runs = []automationrpc.RunRecord{}
	var rows []domain.Automation
	var enabledErr, automationErr error
	var wg sync.WaitGroup
	wg.Go(func() {
		blob, err := a.svc.ReadModuleBlob(a.ctx(), a.uid, catalog.ModAutomations)
		enabled, enabledErr = blob.Enabled, err
	})
	wg.Go(func() {
		if !creating {
			automation, automationErr = a.svc.AutomationGet(a.ctx(), a.uid, id)
		}
	})
	wg.Go(func() {
		if creating {
			return
		}
		if listed, err := a.svc.AutomationRuns(a.ctx(), a.uid, id, 0); err == nil && listed != nil {
			runs = listed
		}
	})
	wg.Go(func() { rows, _ = a.svc.AutomationList(a.ctx(), a.uid) })
	wg.Wait()
	if err := errors.Join(enabledErr, automationErr); err != nil {
		return nil, err
	}
	return inertia.Props{"id": id, "enabled": enabled, "automation": automation, "missing": !creating && automation == nil, "runs": runs, "others": services.AutomationOthers(rows, id)}, nil
}

func ShowEditor(r *web.Request) *web.Response {
	id := r.PathValue("id")
	return moduleLoad(r, "AutomationEditor", func(a actor) (inertia.Props, error) { return readEditor(a, id) }, func() inertia.Props { return blankEditor(id) })
}

func saveGuard(r *web.Request) (actor, *web.Response) {
	a, ok := newActor(r)
	var denied *web.Response
	if ok {
		denied = a.deniedFail()
	}
	if denied == nil {
		denied = gate.GateModulePage(session.Current(r), catalog.ModAutomations)
	}
	if denied == nil && !ok {
		denied = forms.Fail(r, http.StatusUnauthorized, map[string]any{"ok": false, "error": "Not signed in."})
	}
	return a, denied
}

func saveAction(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	a, denied := saveGuard(r)
	if denied != nil {
		return denied
	}
	form, err := forms.ReadForm(r)
	if err != nil {
		return web.Fail(err)
	}
	outcome, savedID, err := saveDraft(commands.ModuleCall{Request: r, UserID: a.uid, Form: form})
	switch {
	case err != nil:
		svc.Log.Error("[automations] save failed", zap.Error(err))
		return forms.Fail(r, rpc.ClientStatus(err), map[string]any{"ok": false, "error": a.tr("Could not update. Try again in a moment.")})
	case outcome.Refusal != nil:
		return forms.Fail(r, outcome.Refusal.Status, outcome.Refusal.Data)
	case outcome.Invalid:
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"ok": false, "error": a.tr("Invalid automation.")})
	}
	svc.AuditImpersonation(r.Context(), cur, "automations:save", outcome.Detail)
	return forms.Ok(r, map[string]any{"ok": true, "id": savedID})
}

func EditorAction(r *web.Request) *web.Response {
	switch name := forms.ActionName(r); name {
	case "save":
		return saveAction(r)
	case "run":
		return mutate("run", "Missing automation name.", runAutomation)(r)
	default:
		return forms.UnknownAction(name)
	}
}
