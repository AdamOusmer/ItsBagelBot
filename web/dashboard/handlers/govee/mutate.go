// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package govee

import (
	"net/http"
	"strconv"

	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"

	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/services"
)

type (
	call    = commands.ModuleCall
	outcome = commands.ModuleOutcome
)

func store(c call) *services.GoveeStore {
	return services.From(c.Request.Context()).GoveeStore(c.UserID)
}

func refusal(status int, body map[string]any) outcome {
	return outcome{Refusal: &commands.ModuleRefusal{Status: status, Data: body}}
}

func failed(message string) outcome {
	return refusal(http.StatusBadRequest, map[string]any{"ok": false, "error": message})
}

func rewardOutcome(failure *services.RewardFailure, detail string) outcome {
	if failure == nil {
		return outcome{Detail: detail}
	}
	status, body := failure.Refusal()
	return refusal(status, body)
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

var operations = map[string]web.Handler{
	"saveKey":      action("key_set", "Enter your Govee API key.", saveKey),
	"clearKey":     action("key_clear", "Invalid request.", clearKey),
	"saveReward":   action("reward", "Pick a light first.", saveReward),
	"deleteReward": action("reward_delete", "Pick a light first.", deleteReward),
	"saveGroup":    action("group", "Pick a light first.", saveGroup),
	"deleteGroup":  action("group_delete", "Pick a light first.", deleteGroup),
	"toggle":       action("toggle", "Invalid request.", toggle),
}

func action(op, invalid string, run commands.ModuleMutation) web.Handler {
	return commands.ModuleAction(catalog.ModGovee, op, run, commands.ModuleActionOpts{Invalid: invalid})
}

func Action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	handle, known := operations[name]
	if !known {
		return forms.UnknownAction(name)
	}
	return handle(r)
}

func saveKey(c call) (outcome, error) {
	key := importer.TrimJS(c.Form.Text("key"))
	if key == "" {
		return outcome{Invalid: true}, nil
	}
	result, err := store(c).SetKey(c.Request.Context(), key)
	if err == nil && result.Code == services.KeyUnchecked {
		return outcome{Payload: map[string]any{"code": services.KeyUnchecked}}, nil
	}
	return keyOutcome(result), err
}

func clearKey(c call) (outcome, error) {
	result, err := store(c).ClearKey(c.Request.Context())
	return keyOutcome(result), err
}

func saveReward(c call) (outcome, error) {
	device, draft, message := parseRewardForm(c.Form)
	if message != "" {
		return failed(message), nil
	}
	linked := services.RewardID(importer.TrimJS(c.Form.Text("reward_id")))
	failure, err := store(c).SaveReward(c.Request.Context(), device, linked, draft)
	return rewardOutcome(failure, draft.Title), err
}

func deleteReward(c call) (outcome, error) {
	deviceID := importer.TrimJS(c.Form.Text("device"))
	if deviceID == "" {
		return outcome{Invalid: true}, nil
	}
	var linked *services.RewardID
	if _, present := c.Form["reward_id"]; present {
		linked = new(services.RewardID(importer.TrimJS(c.Form.Text("reward_id"))))
	}
	failure, err := store(c).DeleteReward(c.Request.Context(), deviceID, linked)
	return rewardOutcome(failure, deviceID), err
}

func saveGroup(c call) (outcome, error) {
	group, valid := parseGroupInput(c.Form)
	if !valid {
		return outcome{Invalid: true}, nil
	}
	draft, message := parseRewardDraft(c.Form)
	if message != "" {
		return failed(message), nil
	}
	failure, err := store(c).SaveGroup(c.Request.Context(), group, draft)
	return rewardOutcome(failure, draft.Title), err
}

func deleteGroup(c call) (outcome, error) {
	rewardID := importer.TrimJS(c.Form.Text("reward_id"))
	if rewardID == "" {
		return outcome{Invalid: true}, nil
	}
	failure, err := store(c).DeleteGroup(c.Request.Context(), rewardID)
	return rewardOutcome(failure, rewardID), err
}

func toggle(c call) (outcome, error) {
	enabled := c.Form.Checked("is_enabled")
	return outcome{Detail: strconv.FormatBool(enabled)}, store(c).SetEnabled(c.Request.Context(), enabled)
}
