// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package campaigns

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/forms"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/actions"
	"ItsBagelBot/web/admin/handlers/engagement"
	"ItsBagelBot/web/admin/services"
)

type historyBundle struct {
	Campaigns []usersrpc.CampaignView `json:"campaigns"`
	Degraded  bool                    `json:"degraded"`
}

func readHistory(ctx context.Context, actorID string) historyBundle {
	campaigns, err := services.From(ctx).CampaignList(ctx, actorID)
	if err != nil {
		return historyBundle{Campaigns: []usersrpc.CampaignView{}, Degraded: true}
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
	return actions.Audited(r, entry, func(ctx context.Context) (usersrpc.CampaignView, error) {
		return services.From(ctx).CampaignSave(ctx, services.CampaignDraft{ActorID: admin.ID, Name: name})
	}, func(created usersrpc.CampaignView) *web.Response {
		return actions.Ok(r, actions.Text(r, "admin.campaigns.created", nil), map[string]any{"campaign": map[string]any{"id": created.ID}})
	})
}
