// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/rpc/projection"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/dashboard/handlers/modules"
	"ItsBagelBot/web/dashboard/platform/forms"
	"ItsBagelBot/web/dashboard/services"
)

const accountMax = 64

var setupFeatures = []string{"songqueue", "mcsr", "valorant"}

var linkFields = map[string][]string{
	"mcsr":     {"account"},
	"valorant": {"account", "platform"},
}

func pickedFeatures(form forms.Form) []string {
	return slices.DeleteFunc(form.All("feature"), func(name string) bool { return !slices.Contains(setupFeatures, name) })
}

type linkRequest struct {
	def     catalog.ModuleDef
	partial string
}

func accountValid(account string) bool {
	size := utf8.RuneCountInString(account)
	return size > 0 && size <= accountMax
}

func parseLink(form forms.Form) (linkRequest, bool) {
	fields, known := linkFields[form.Text("feature")]
	def, found := catalog.Module(form.Text("feature"))
	if !known || !found {
		return linkRequest{}, false
	}
	partial := map[string]string{}
	for _, key := range fields {
		partial[key] = strings.TrimSpace(form.Text(key))
	}
	raw, err := json.Marshal(partial)
	return linkRequest{def: def, partial: string(raw)}, err == nil && accountValid(partial["account"])
}

func linkForm(rows []projection.ModuleView, link linkRequest) forms.Form {
	form := forms.Form{"partial": link.partial, "expected_rev": "0"}
	for _, row := range rows {
		if row.Name != link.def.ID {
			continue
		}
		form["expected_rev"] = strconv.Itoa(row.Revision)
		if row.IsEnabled {
			form["is_enabled"] = "on"
		}
	}
	return form
}

func linkAccount(r *web.Request, userID string, link linkRequest) *web.Response {
	rows, err := services.From(r.Context()).ListModulesForEditing(r.Context(), userID)
	if err != nil {
		return failText(r, http.StatusBadGateway, "onboarding.saveError")
	}
	response, _ := modules.PatchSettings(r, link.def, linkForm(rows, link))
	return response
}
