// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package modules

import (
	"net/http"
	"slices"
	"time"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	freshReadCookie = "bagel_module_fresh"
	freshReadMaxAge = 30 * time.Second
)

func freshCookie(r *web.Request, id string, set bool) *http.Cookie {
	fresh := cookie.Forget(freshReadCookie)
	if set {
		fresh = cookie.New(freshReadCookie, "1", freshReadMaxAge)
	}
	fresh.Path = "/modules/" + id
	return fresh
}

func moduleOn(rows []contract.ModuleView, name string) bool {
	row := commands.ModuleRow(rows, name)
	return row != nil && row.IsEnabled
}

func requiredModulesOff(def catalog.ModuleDef, rows []contract.ModuleView) []string {
	off := []string{}
	for _, field := range def.Settings {
		if needsEnabling(rows, off, field.Requires) {
			off = append(off, field.Requires)
		}
	}
	return off
}

func needsEnabling(rows []contract.ModuleView, off []string, required string) bool {
	if required == "" || slices.Contains(off, required) {
		return false
	}
	return !moduleOn(rows, required)
}

func voiceAllowed(def catalog.ModuleDef, premium func() bool) bool {
	return slices.ContainsFunc(def.Replies, func(reply catalog.Reply) bool { return reply.VoiceAlert != "" }) && premium()
}

func Show(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	if res := gate.GateSection(cur, section); res != nil {
		return res
	}
	id := r.PathValue("id")
	def, found := catalog.Module(id)
	if !found || def.Hidden {
		return web.Abortf(http.StatusNotFound, "%s", text(r, svc, "Unknown module"))
	}
	if def.Href != "" {
		return web.Redirect(def.Href).WithStatus(http.StatusFound)
	}
	ctx := r.Context()
	locked := gate.ModuleLocked(ctx, svc, cur, def)
	allowed := voiceAllowed(def, func() bool { return gate.BroadcasterPremium(ctx, svc, cur) })
	if res := gate.GateModulePage(cur, def.ID); res != nil {
		return res
	}
	props := inertia.Props{"def": def, "locked": locked, "voiceAllowed": allowed, "enabled": def.DefaultEnabled, "config": map[string]string{}, "revision": 0, "requiresOff": []string{}}
	fresh := r.CookieValue(freshReadCookie) != ""
	fillProps(r, cur.EffectiveID(), def, props)
	res := inertia.Render("ModuleEditor", props)
	if fresh {
		res = res.WithCookie(freshCookie(r, id, false))
	}
	return res
}

func fillProps(r *web.Request, userID string, def catalog.ModuleDef, props inertia.Props) {
	svc := services.From(r.Context())
	read := svc.ListModules
	if r.CookieValue(freshReadCookie) != "" {
		read = svc.ListModulesForEditing
	}
	rows, err := read(r.Context(), userID)
	if err != nil {
		props["degraded"] = true
		return
	}
	fill(props, def, rows)
}

func fill(props inertia.Props, def catalog.ModuleDef, rows []contract.ModuleView) {
	row := commands.ModuleRow(rows, def.ID)
	props["config"], props["revision"] = services.ModuleEditState(row)
	if row != nil {
		props["enabled"] = row.IsEnabled
	}
	props["requiresOff"] = requiredModulesOff(def, rows)
}
