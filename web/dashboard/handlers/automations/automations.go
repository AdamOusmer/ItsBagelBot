// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automations

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	flow "ItsBagelBot/pkg/automation"
	"ItsBagelBot/web/dashboard/services"
)

const flowsUploadLimit = 32 << 20

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/automations", redirectRecipe)
	r.Get("/automations/{id}", redirectRecipe)
	r.Get("/flows", ShowFlows)
	r.Post("/flows", FlowsAction).Limits(web.Limits{Uploads: flowsUploadLimit})
	r.Get("/flows/{id}", ShowFlowEditor)
	r.Post("/flows/{id}", FlowEditorAction)
}

func redirectRecipe(r *web.Request) *web.Response {
	id := r.PathValue("id")
	if id == "" {
		return web.Redirect("/flows").WithStatus(http.StatusFound)
	}
	if id != flow.NewFlowID {
		id = flow.FlowRouteID(flow.FlowRef{Layer: "automation", ID: id})
	}
	return web.Redirect("/flows/" + id).WithStatus(http.StatusFound)
}
