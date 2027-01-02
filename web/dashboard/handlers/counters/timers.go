// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package counters

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/platform/rpc"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/services"
)

func showTimers(r *web.Request) *web.Response {
	return page{
		component: "Timers",
		module:    catalog.ModTimers,
		read: func(ctx context.Context, uid string) (inertia.Props, error) {
			view, err := services.From(ctx).ReadTimers(ctx, uid)
			return inertia.Props{"enabled": view.Enabled, "timers": view.Timers}, err
		},
		blank: func() inertia.Props {
			return inertia.Props{"enabled": false, "timers": []json.RawMessage{}}
		},
	}.render(r)
}

func createTimer(c call) (outcome, error) {
	draft := services.ParseTimer(c.Form.Text("timer"))
	if draft == nil {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	return done(draft.Message), svc.CreateTimer(ctx, c.UserID, *draft, c.Form.Text("restore") == "1")
}

func changedElsewhere() outcome {
	return outcome{Refusal: &commands.ModuleRefusal{Status: http.StatusConflict, Data: map[string]any{"ok": false, "code": "conflict"}}}
}

func updateTimer(c call) (outcome, error) {
	draft := services.ParseTimer(c.Form.Text("timer"))
	if draft == nil || draft.ID == "" {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	err := svc.UpdateTimer(ctx, c.UserID, services.TimerEdit{Opened: c.Form.Text("before"), Draft: *draft})
	if rpc.CodeOf(err) == rpc.CodeConflict {
		return changedElsewhere(), nil
	}
	return done(draft.Message), err
}

func switchTimer(c call) (outcome, error) {
	id, enabled := c.Form.Text("id"), c.Form.Checked("is_enabled")
	if id == "" {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	return done(id + "=" + strconv.FormatBool(enabled)), svc.SetTimerEnabled(ctx, c.UserID, id, enabled)
}

func deleteTimer(c call) (outcome, error) {
	id := c.Form.Text("id")
	if id == "" {
		return invalid(), nil
	}
	ctx, svc := environment(c)
	return done(id), svc.DeleteTimer(ctx, c.UserID, id)
}

func toggleTimers(c call) (outcome, error) {
	enabled := c.Form.Checked("is_enabled")
	ctx, svc := environment(c)
	return done(strconv.FormatBool(enabled)), svc.SetTimersEnabled(ctx, c.UserID, enabled)
}

var invalidTimer = commands.ModuleActionOpts{Invalid: "Invalid timer."}

var timerActions = map[string]web.Handler{
	"create":     timersModule.action("create", invalidTimer, createTimer),
	"update":     timersModule.action("update", invalidTimer, updateTimer),
	"visibility": timersModule.action("visibility", invalidTimer, switchTimer),
	"delete":     timersModule.action("delete", commands.ModuleActionOpts{Invalid: "Missing timer id."}, deleteTimer),
	"toggle":     timersModule.action("toggle", invalidTimer, toggleTimers),
}

func timerAction(r *web.Request) *web.Response {
	return dispatch(r, timerActions)
}
