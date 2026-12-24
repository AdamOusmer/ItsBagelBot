// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	"maps"
	"net/http"
	"strconv"

	"ItsBagelBot/pkg/importer"

	"go.laravel.com/web"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/services"
)

type (
	call     = commands.ModuleCall
	outcome  = commands.ModuleOutcome
	mutation func(*services.LightStore, call) (outcome, error)
)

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

type operation struct {
	audit   string
	invalid string
	run     mutation
}

var operations = map[string]operation{
	"saveReward":   {"reward", "Pick a light first.", saveReward},
	"deleteReward": {"reward_delete", "Pick a light first.", deleteReward},
	"saveGroup":    {"group", "Pick a light first.", saveGroup},
	"deleteGroup":  {"group_delete", "Pick a light first.", deleteGroup},
	"toggle":       {"toggle", "Invalid request.", toggle},
}

func (b brand) mutate(op operation) web.Handler {
	return commands.ModuleAction(b.module, op.audit, func(c call) (outcome, error) {
		return op.run(services.From(c.Request.Context()).LightStore(b.module, c.UserID), c)
	}, commands.ModuleActionOpts{Invalid: op.invalid})
}

func (b brand) action() web.Handler {
	handlers := maps.Clone(b.connection)
	for name, op := range operations {
		handlers[name] = b.mutate(op)
	}
	return func(r *web.Request) *web.Response {
		name := forms.ActionName(r)
		handle, known := handlers[name]
		if !known {
			return forms.UnknownAction(name)
		}
		return handle(r)
	}
}

func saveReward(store *services.LightStore, c call) (outcome, error) {
	device, draft, message := parseRewardForm(c.Form)
	if message != "" {
		return failed(message), nil
	}
	failure, err := store.SaveReward(c.Request.Context(), device, draft)
	return rewardOutcome(failure, draft.Title), err
}

func deleteReward(store *services.LightStore, c call) (outcome, error) {
	deviceID := importer.TrimJS(c.Form.Text("device"))
	if deviceID == "" {
		return outcome{Invalid: true}, nil
	}
	failure, err := store.DeleteReward(c.Request.Context(), deviceID)
	return rewardOutcome(failure, deviceID), err
}

func saveGroup(store *services.LightStore, c call) (outcome, error) {
	group, valid := parseGroupInput(c.Form)
	if !valid {
		return outcome{Invalid: true}, nil
	}
	draft, message := parseRewardDraft(c.Form)
	if message != "" {
		return failed(message), nil
	}
	failure, err := store.SaveGroup(c.Request.Context(), group, draft)
	return rewardOutcome(failure, draft.Title), err
}

func deleteGroup(store *services.LightStore, c call) (outcome, error) {
	rewardID := importer.TrimJS(c.Form.Text("reward_id"))
	if rewardID == "" {
		return outcome{Invalid: true}, nil
	}
	failure, err := store.DeleteGroup(c.Request.Context(), rewardID)
	return rewardOutcome(failure, rewardID), err
}

func toggle(store *services.LightStore, c call) (outcome, error) {
	enabled := c.Form.Checked("is_enabled")
	return outcome{Detail: strconv.FormatBool(enabled)}, store.SetEnabled(c.Request.Context(), enabled)
}
