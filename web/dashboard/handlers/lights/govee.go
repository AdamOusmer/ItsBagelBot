// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	"net/http"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/services"
)

var goveeKeyActions = map[string]web.Handler{
	"saveKey":  commands.ModuleAction(catalog.ModGovee, "key_set", saveKey, commands.ModuleActionOpts{Invalid: "Enter your Govee API key."}),
	"clearKey": commands.ModuleAction(catalog.ModGovee, "key_clear", clearKey, commands.ModuleActionOpts{Invalid: "Invalid request."}),
}

func keyOutcome(result services.GoveeKeyResult) outcome {
	switch {
	case result.Error != "":
		return failed(result.Error)
	case result.Code != "":
		return refusal(http.StatusBadRequest, map[string]any{"ok": false, "code": result.Code})
	}
	return outcome{}
}

func saveKey(c call) (outcome, error) {
	key := importer.TrimJS(c.Form.Text("key"))
	if key == "" {
		return outcome{Invalid: true}, nil
	}
	result, err := services.From(c.Request.Context()).GoveeKeys(c.UserID).Set(c.Request.Context(), key)
	if err == nil && result.Code == services.KeyUnchecked {
		return outcome{Payload: map[string]any{"code": services.KeyUnchecked}}, nil
	}
	return keyOutcome(result), err
}

func clearKey(c call) (outcome, error) {
	result, err := services.From(c.Request.Context()).GoveeKeys(c.UserID).Clear(c.Request.Context())
	return keyOutcome(result), err
}
