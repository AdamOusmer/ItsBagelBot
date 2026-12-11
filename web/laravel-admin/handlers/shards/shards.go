// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package shards

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/kit"
	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/services"
)

const (
	fleetGroup  = "fleet"
	trialsGroup = "trials"
)

func show(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		admin := access.RequireAdmin(r)
		if admin == nil {
			return web.Abort(http.StatusForbidden)
		}
		canViewTrials := access.Allows(admin.Role, access.TrialsManage)
		props := inertia.Props{
			"canViewTrials": canViewTrials,
			"fleet": inertia.Defer(func(ctx context.Context) (services.ShardFleet, error) {
				return s.ShardFleet(ctx), nil
			}, fleetGroup),
			"trials": nil,
		}
		if canViewTrials {
			props["trials"] = inertia.Defer(func(ctx context.Context) (*services.TrialSnapshot, error) {
				return s.TrialsOrNil(ctx), nil
			}, trialsGroup)
		}
		return inertia.Render("Admin/Shards", props)
	}
}

func snapshot(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if access.RequireAdmin(r) == nil {
			return web.JSON(map[string]string{"message": "forbidden"}).WithStatus(http.StatusForbidden)
		}
		current, err := s.ShardSnapshot(r.Context())
		if err != nil {
			return web.JSON(map[string]any{"snapshot": nil}).WithStatus(http.StatusServiceUnavailable).WithHeader("Cache-Control", "no-store")
		}
		return web.JSON(map[string]any{"snapshot": current}).WithHeader("Cache-Control", "no-store")
	}
}

type change struct {
	detail string
	run    func(context.Context) (services.ShardSnapshot, error)
}

type mutation struct {
	action     string
	invalidKey string
	failureKey string
	parse      func(*services.Services, *web.Request) (change, bool)
	notice     func(*web.Request, services.ShardSnapshot) string
}

func validCount(count int64) bool {
	return count > 0 && count <= kit.MaxSafeInteger
}

func parseCount(s *services.Services, r *web.Request) (change, bool) {
	value := strings.TrimSpace(r.PostFormValue("count"))
	if value == "" || strings.Trim(value, "0123456789") != "" {
		return change{}, false
	}
	count, err := strconv.ParseInt(value, 10, 64)
	if err != nil || !validCount(count) {
		return change{}, false
	}
	return change{detail: value, run: func(ctx context.Context) (services.ShardSnapshot, error) {
		return s.ShardScale(ctx, int(count))
	}}, true
}

func parseEnabled(s *services.Services, r *web.Request) (change, bool) {
	value := r.PostFormValue("enabled")
	if value != "true" && value != "false" {
		return change{}, false
	}
	return change{detail: value, run: func(ctx context.Context) (services.ShardSnapshot, error) {
		return s.ShardAutoscale(ctx, value == "true")
	}}, true
}

func scaledNotice(r *web.Request, snapshot services.ShardSnapshot) string {
	return actions.Text(r, "admin.shards.scaled", map[string]string{"count": strconv.Itoa(snapshot.DesiredCount)})
}

func autoscaleNotice(r *web.Request, snapshot services.ShardSnapshot) string {
	if snapshot.Autoscale {
		return actions.Text(r, "admin.shards.autoscaleEnabled", nil)
	}
	return actions.Text(r, "admin.shards.autoscaleDisabled", nil)
}

var mutations = map[string]mutation{
	"scale": {
		action: "shard_scale", invalidKey: "admin.action.countPositive", failureKey: "admin.shards.scaleFailed",
		parse: parseCount, notice: scaledNotice,
	},
	"autoscale": {
		action: "shard_autoscale", invalidKey: "admin.shards.autoscaleFailed", failureKey: "admin.shards.autoscaleFailed",
		parse: parseEnabled, notice: autoscaleNotice,
	},
}

func act(s *services.Services) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		name := forms.ActionName(r)
		spec, known := mutations[name]
		if !known {
			return forms.UnknownAction(name)
		}
		admin := access.RequireRole(r, access.ShardsScale)
		if admin == nil {
			return actions.Forbidden(r)
		}
		requested, valid := spec.parse(s, r)
		if !valid {
			return actions.Fail(r, http.StatusBadRequest, actions.Text(r, spec.invalidKey, nil))
		}
		current, err := requested.run(r.Context())
		line := services.AuditLine{Action: spec.action, Target: "ingress", Detail: requested.detail, OK: err == nil}
		if err != nil {
			line.Error = err.Error()
		}
		actions.Record(r, admin, line)
		if err != nil {
			return actions.Fail(r, http.StatusInternalServerError, actions.Text(r, spec.failureKey, nil))
		}
		return actions.Ok(r, spec.notice(r, current), map[string]any{"snapshot": current})
	}
}
