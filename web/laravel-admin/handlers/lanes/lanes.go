// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lanes

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/services"
)

type operation struct {
	action     string
	failureKey string
	run        func(*services.Services, context.Context, services.LaneRef) (services.LaneMutation, error)
}

var operations = map[string]operation{
	"alias":   {action: "lane_alias", failureKey: "admin.lanes.renameFailed", run: (*services.Services).LaneAlias},
	"durable": {action: "lane_durable", failureKey: "admin.lanes.durableFailed", run: (*services.Services).LaneDurable},
	"delete":  {action: "lane_delete", failureKey: "admin.lanes.deleteFailed", run: (*services.Services).LaneDelete},
}

func show(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if access.RequireAdmin(r) == nil {
			return web.Abort(http.StatusForbidden)
		}
		return inertia.Render("Admin/Lanes", inertia.Props{
			"lanes": inertia.Defer(func(ctx context.Context) (services.LanesResult, error) {
				return s.LoadLanes(ctx), nil
			}, "lanes"),
		})
	}
}

func data(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if access.RequireAdmin(r) == nil {
			return web.JSON(map[string]string{"message": "forbidden"}).WithStatus(http.StatusForbidden)
		}
		return web.JSON(s.LoadLanes(r.Context())).WithHeader("Cache-Control", "private, no-store")
	}
}

func notice(r *web.Request, status int, key string) *web.Response {
	return forms.Fail(r, status, map[string]any{"notice": actions.Text(r, key, nil)})
}

func act(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		name := forms.ActionName(r)
		op, known := operations[name]
		if !known {
			return forms.UnknownAction(name)
		}
		admin := access.RequireRole(r, access.LanesMutate)
		if admin == nil {
			return notice(r, http.StatusForbidden, "admin.action.forbidden")
		}
		lane := services.LaneRef{Stream: r.PostFormValue("stream"), Consumer: r.PostFormValue("consumer"), Alias: r.PostFormValue("alias")}
		result, err := op.run(s, r.Context(), lane)
		line := services.AuditLine{Action: op.action, Target: lane.Stream + "/" + lane.Consumer, OK: err == nil && result.OK, Error: result.Error}
		if err != nil {
			line.Error = err.Error()
		}
		actions.Record(r, admin, line)
		switch {
		case err != nil:
			return notice(r, http.StatusBadGateway, op.failureKey)
		case !result.OK:
			return notice(r, http.StatusConflict, op.failureKey)
		default:
			return forms.Ok(r, map[string]any{"ok": true})
		}
	}
}
