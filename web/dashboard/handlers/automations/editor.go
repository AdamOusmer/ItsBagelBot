// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"errors"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	domain "ItsBagelBot/internal/domain/automation"
	automationrpc "ItsBagelBot/internal/domain/rpc/automation"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/rpc"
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

var editorActions = forms.Actions{
	"save": mutate("save", "Invalid automation.", saveDraft),
	"run":  listActions["run"],
}
