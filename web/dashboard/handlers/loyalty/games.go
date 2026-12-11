// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package loyalty

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/web"

	contract "ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/handlers/modules"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

type gameView struct {
	ID       string            `json:"id"`
	Enabled  bool              `json:"enabled"`
	Config   map[string]string `json:"config"`
	Revision int               `json:"revision"`
}

func normalizeMidCount(config map[string]string) {
	switch config["midCountEnabled"] {
	case "true":
		config["midCountEnabled"] = "on"
	case "false":
		config["midCountEnabled"] = "off"
	}
}

func gameSettings(rows []contract.ModuleView) []gameView {
	games := []gameView{}
	for _, def := range catalog.Children(catalog.ModLoyalty) {
		row := commands.ModuleRow(rows, def.ID)
		config, revision := services.ModuleEditState(row)
		if def.ID == catalog.ModRaffle {
			normalizeMidCount(config)
		}
		enabled := def.DefaultEnabled
		if row != nil {
			enabled = row.IsEnabled
		}
		games = append(games, gameView{ID: def.ID, Enabled: enabled, Config: config, Revision: revision})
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
	games := catalog.Children(catalog.ModLoyalty)
	i := slices.IndexFunc(games, func(def catalog.ModuleDef) bool { return def.ID == id })
	if i < 0 {
		return catalog.ModuleDef{}, false
	}
	return games[i], true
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
