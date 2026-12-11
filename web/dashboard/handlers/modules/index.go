// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"net/http"
	"sync"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const section = "modules"

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/modules", Index)
	r.Post("/modules", Action)
	r.Get("/modules/{id}", Show)
	r.Post("/modules/{id}", EditorAction)
}

type moduleState struct {
	ID       string            `json:"id"`
	Enabled  bool              `json:"enabled"`
	Revision int               `json:"revision"`
	Config   map[string]string `json:"config"`
	Locked   bool              `json:"locked"`
}

func merge(rows []contract.ModuleView, cur *session.Session, premium bool) []moduleState {
	states := []moduleState{}
	for _, def := range catalog.Modules() {
		if !def.Indexable() || !gate.DelegateCanOpen(def, cur) {
			continue
		}
		row := commands.ModuleRow(rows, def.ID)
		config, revision := services.ModuleEditState(row)
		enabled := def.DefaultEnabled
		if row != nil {
			enabled = row.IsEnabled
		}
		states = append(states, moduleState{ID: def.ID, Enabled: enabled || !def.Toggleable(), Revision: revision, Config: config, Locked: def.BetaLocked(premium)})
	}
	return states
}

func Index(r *web.Request) *web.Response {
	ctx, svc := r.Context(), services.From(r.Context())
	cur := session.Current(r)
	if res := gate.GateSection(cur, section); res != nil {
		return res
	}
	var (
		premium bool
		rows    []contract.ModuleView
		err     error
		wg      sync.WaitGroup
	)
	wg.Go(func() { premium = gate.BroadcasterPremium(ctx, svc, cur) })
	wg.Go(func() { rows, err = svc.ListModules(ctx, cur.EffectiveID()) })
	wg.Wait()
	if err != nil {
		return inertia.Render("Modules", inertia.Props{"modules": merge(nil, cur, premium), "degraded": true})
	}
	return inertia.Render("Modules", inertia.Props{"modules": merge(rows, cur, premium)})
}

func userToggleable(def catalog.ModuleDef, found bool) bool {
	return found && def.Toggleable() && def.Parent == ""
}

func Action(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	if res := gate.GateSection(cur, section); res != nil {
		return res
	}
	if cur == nil {
		return notSignedIn(r, svc)
	}
	if name := forms.ActionName(r); name != "toggle" {
		return forms.UnknownAction(name)
	}
	form, err := forms.ReadForm(r)
	if err != nil {
		return web.Fail(err)
	}
	name := form.Text("name")
	def, found := catalog.Module(name)
	if !userToggleable(def, found) {
		return refuse(r, svc, http.StatusBadRequest, "Unknown module.")
	}
	if status, message := gate.ModuleWriteDenial(r.Context(), svc, cur, def); status != 0 {
		return refuse(r, svc, status, message)
	}
	return flip(r, svc, cur, moduleFlip{name: name, enabled: form.Checked("is_enabled")})
}

type moduleFlip struct {
	name    string
	enabled bool
}

func flip(r *web.Request, svc *services.Services, cur *session.Session, change moduleFlip) *web.Response {
	ctx, uid, name, enabled := r.Context(), cur.EffectiveID(), change.name, change.enabled
	saved, err := svc.SetModuleEnabled(ctx, uid, name, enabled)
	if err == nil && !enabled {
		err = svc.DisableChildren(ctx, uid, name)
	}
	if err != nil {
		svc.Log.Error("module toggle failed", zap.String("module", name), zap.Error(err))
		return forms.Fail(r, rpc.ClientStatus(err), map[string]any{"ok": false})
	}
	svc.AuditImpersonation(ctx, cur, "module:toggle", name+"="+boolText(enabled))
	data := map[string]any{"ok": true, "name": name, "enabled": enabled}
	if saved != nil && saved.Revision != 0 {
		data["revision"] = saved.Revision
	}
	return forms.Ok(r, data)
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
