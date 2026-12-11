// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package trials

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/services"
)

const noticePrefix = "admin.trials.action."

var broadcasterID = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

var failureReasons = map[string]string{
	"invalid_id":         "invalidId",
	"invalid_request":    "invalidId",
	"already_registered": "alreadyRegistered",
	"full":               "full",
	"not_found":          "notFound",
	"stopping":           "stopping",
}

type operation struct {
	name         string
	needsEnabled bool
	apply        func(ctx context.Context, s *services.Services, id string, enabled bool) (string, error)
}

func addTrial(ctx context.Context, s *services.Services, id string, _ bool) (string, error) {
	return "added", s.TrialAdd(ctx, id)
}

func removeTrial(ctx context.Context, s *services.Services, id string, _ bool) (string, error) {
	return "removed", s.TrialRemove(ctx, id)
}

func toggleTrial(ctx context.Context, s *services.Services, id string, enabled bool) (string, error) {
	notice := "disabled"
	if enabled {
		notice = "enabled"
	}
	return notice, s.TrialSetEnabled(ctx, id, enabled)
}

var operations = map[string]operation{
	"add":         {name: "add", apply: addTrial},
	"remove":      {name: "remove", apply: removeTrial},
	"set_enabled": {name: "set_enabled", needsEnabled: true, apply: toggleTrial},
}

func show(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		admin := access.RequireAdmin(r)
		if admin == nil {
			return web.Abort(http.StatusForbidden)
		}
		if !access.Allows(admin.Role, access.TrialsManage) {
			return web.Redirect("/").WithStatus(http.StatusFound)
		}
		return inertia.Render("Admin/Trials", inertia.Props{
			"snapshot": inertia.Defer(func(ctx context.Context) (*services.TrialSnapshot, error) {
				return s.TrialsOrNil(ctx), nil
			}, "trials"),
		})
	}
}

func snapshot(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if access.RequireRole(r, access.TrialsManage) == nil {
			return web.JSON(map[string]string{"message": "forbidden"}).WithStatus(http.StatusForbidden)
		}
		current, err := s.TrialList(r.Context())
		if err != nil {
			return web.JSON(map[string]string{"message": "Trial state is unavailable."}).WithStatus(http.StatusServiceUnavailable)
		}
		return web.JSON(map[string]any{"snapshot": current}).WithHeader("Cache-Control", "no-store")
	}
}

func fail(r *web.Request, reason string) *web.Response {
	return actions.Fail(r, http.StatusBadRequest, actions.Text(r, noticePrefix+reason, nil))
}

func validEnabled(value string) bool { return value == "true" || value == "false" }

func parse(r *web.Request, op operation) (id string, enabled bool, reason string) {
	id = strings.TrimSpace(r.PostFormValue("broadcaster_id"))
	if !broadcasterID.MatchString(id) {
		if op.name == "add" {
			return "", false, "idRequired"
		}
		return "", false, "invalidId"
	}
	value := r.PostFormValue("enabled")
	if op.needsEnabled && !validEnabled(value) {
		return "", false, "invalidEnabled"
	}
	return id, value == "true", ""
}

func act(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		name := forms.ActionName(r)
		op, known := operations[name]
		if !known {
			return forms.UnknownAction(name)
		}
		admin := access.RequireRole(r, access.TrialsManage)
		if admin == nil {
			return actions.Forbidden(r)
		}
		id, enabled, reason := parse(r, op)
		if reason != "" {
			return fail(r, reason)
		}
		notice, err := op.apply(r.Context(), s, id, enabled)
		line := services.AuditLine{Action: "trial_" + op.name, Target: id, OK: err == nil}
		if op.needsEnabled {
			line.Detail = r.PostFormValue("enabled")
		}
		if err != nil {
			line.Error = err.Error()
		}
		actions.Record(r, admin, line)
		if err != nil {
			return fail(r, failureReason(err))
		}
		return forms.Ok(r, map[string]any{"ok": true, "notice": actions.Text(r, noticePrefix+notice, map[string]string{"id": id})})
	}
}

func failureReason(err error) string {
	if reason, known := failureReasons[err.Error()]; known {
		return reason
	}
	return "unavailable"
}
