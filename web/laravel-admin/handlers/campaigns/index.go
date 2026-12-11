// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package campaigns

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

type historyBundle struct {
	Campaigns []services.CampaignWire `json:"campaigns"`
	Degraded  bool                    `json:"degraded"`
}

func readHistory(ctx context.Context, actorID string) historyBundle {
	campaigns, err := services.From(ctx).CampaignList(ctx, actorID)
	if err != nil {
		return historyBundle{Campaigns: []services.CampaignWire{}, Degraded: true}
	}
	return historyBundle{Campaigns: campaigns}
}

func showIndex(r *web.Request) *web.Response {
	return engagement.Page(r, access.CampaignsManage, func(admin *access.Admin) *web.Response {
		return inertia.Render("Admin/Campaigns/Index", inertia.Props{
			"history": inertia.Defer(func(ctx context.Context) (historyBundle, error) {
				return readHistory(ctx, admin.ID), nil
			}),
		})
	})
}

func indexAction(r *web.Request) *web.Response {
	return engagement.Dispatch(r, map[string]engagement.Action{
		"create": {Key: access.CampaignsManage, Run: createCampaign},
	})
}

func createCampaign(r *web.Request, admin *access.Admin) *web.Response {
	name, refusal := parseName(forms.Values(r)["name"])
	if refusal != nil {
		return actions.Refuse(r, refusal)
	}
	entry := actions.Entry{Admin: admin, Action: "campaign_create", Target: name}
	return actions.Audited(r, entry, func(ctx context.Context) (services.CampaignWire, error) {
		return services.From(ctx).CampaignSave(ctx, services.CampaignDraft{ActorID: admin.ID, Name: name})
	}, func(created services.CampaignWire) *web.Response {
		return actions.Ok(r, actions.Text(r, "admin.campaigns.created", nil), map[string]any{"campaign": map[string]any{"id": created.ID}})
	})
}
