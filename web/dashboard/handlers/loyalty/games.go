// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty

import (
	"context"
	"net/http"

	"go.laravel.com/web"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/modules"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

var gameDefs = catalog.Children(catalog.ModLoyalty)

func normalizeMidCount(config map[string]string) {
	switch config["midCountEnabled"] {
	case "true":
		config["midCountEnabled"] = "on"
	case "false":
		config["midCountEnabled"] = "off"
	}
}

func gameSettings(rows []contract.ModuleView) []services.ModuleSettings {
	byName := services.IndexModules(rows)
	games := make([]services.ModuleSettings, len(gameDefs))
	for i, def := range gameDefs {
		games[i] = services.EditorSettings(def, byName[def.ID])
		if def.ID == catalog.ModRaffle {
			normalizeMidCount(games[i].Config)
		}
	}
	return games
}

func gameRows(ctx context.Context, svc *services.Services, userID string, fresh bool) []contract.ModuleView {
	read := svc.ListModules
	if fresh {
		read = svc.ListModulesForEditing
	}
	rows, _ := read(ctx, userID)
	return rows
}

func loyaltyGame(id string) (catalog.ModuleDef, bool) {
	def, found := catalog.Module(id)
	return def, found && def.Parent == catalog.ModLoyalty
}

func saveGameSettings(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	cur := session.Current(r)
	if redirect := gate.GateModulePage(cur, catalog.ModLoyalty); redirect != nil {
		return redirect
	}
	if cur == nil {
		return refuse(r, svc, http.StatusUnauthorized, "Not signed in.")
	}
	form, err := forms.ReadForm(r)
	if err != nil {
		return web.Fail(err)
	}
	def, ok := loyaltyGame(form.Text("name"))
	if !ok {
		return forms.Fail(r, http.StatusBadRequest, map[string]any{"ok": false})
	}
	if status, text := gate.ModuleWriteDenial(r.Context(), svc, cur, def); status != 0 {
		return refuse(r, svc, status, text)
	}
	res, fresh := modules.PatchSettings(r, def, form)
	if fresh {
		res = res.WithCookie(gameCookie(true))
	}
	return res
}
