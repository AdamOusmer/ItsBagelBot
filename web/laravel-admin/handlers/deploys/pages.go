// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploys

import (
	"context"
	"net/http"
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

const (
	runsGroup    = "runs"
	plannedGroup = "planned"
	fluxGroup    = "flux"
)

func deferRead[T any](svc *services.Services, group string, read func(*services.Services, context.Context) T) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) (T, error) { return read(svc, ctx), nil }, group)
}

func showIndex(r *web.Request) *web.Response {
	return engagement.Page(r, access.DeploysManage, func(*access.Admin) *web.Response {
		svc := services.From(r.Context())
		return inertia.Render("Admin/Deploys/Index", inertia.Props{
			"runs":    deferRead(svc, runsGroup, (*services.Services).ReadDeployRuns),
			"planned": deferRead(svc, plannedGroup, (*services.Services).ReadDeployPlan),
			"flux":    deferRead(svc, fluxGroup, (*services.Services).ReadDeployFlux),
		})
	})
}

func showRun(r *web.Request) *web.Response {
	return engagement.Page(r, access.DeploysManage, func(*access.Admin) *web.Response {
		run, err := services.From(r.Context()).DeployRun(r.Context(), r.PathValue("id"))
		if err != nil {
			return inertia.Render("Admin/Deploys/RunError").WithStatus(services.DeployStatus(err))
		}
		return inertia.Render("Admin/Deploys/Show", inertia.Props{"run": run})
	})
}

func showNew(r *web.Request) *web.Response {
	return engagement.Page(r, access.DeploysManage, func(*access.Admin) *web.Response {
		svc := services.From(r.Context())
		if id := svc.ActiveDeployRunID(r.Context()); id != "" {
			return web.Redirect("/deploys/" + url.PathEscape(id)).WithStatus(http.StatusSeeOther)
		}
		return inertia.Render("Admin/Deploys/New", inertia.Props{
			"planned": deferRead(svc, plannedGroup, (*services.Services).ReadDeployPlan),
		})
	})
}
