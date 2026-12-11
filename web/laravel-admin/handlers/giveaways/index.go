// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package giveaways

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

type historyBundle struct {
	Giveaways []services.GiveawayWire `json:"giveaways"`
	Degraded  bool                    `json:"degraded"`
}

func readHistory(ctx context.Context, actorID string) historyBundle {
	giveaways, err := services.From(ctx).GiveawaysList(ctx, actorID)
	if err != nil {
		return historyBundle{Giveaways: []services.GiveawayWire{}, Degraded: true}
	}
	return historyBundle{Giveaways: giveaways}
}

func showIndex(r *web.Request) *web.Response {
	return engagement.Page(r, access.GiveawaysManage, func(admin *access.Admin) *web.Response {
		return inertia.Render("Admin/Giveaways/Index", inertia.Props{
			"history": inertia.Defer(func(ctx context.Context) (historyBundle, error) {
				return readHistory(ctx, admin.ID), nil
			}),
		})
	})
}

func indexAction(r *web.Request) *web.Response {
	return engagement.Dispatch(r, map[string]engagement.Action{
		"preview": {Key: access.GiveawaysManage, Run: previewDraft},
		"create":  {Key: access.GiveawaysManage, Run: createDraft},
	})
}

func previewDraft(r *web.Request, admin *access.Admin) *web.Response {
	input, refusal := draftFields(forms.Values(r))
	if refusal != nil {
		return actions.Refuse(r, refusal)
	}
	input.ActorID = admin.ID
	preview, err := services.From(r.Context()).GiveawayPreviewDraft(r.Context(), input.GiveawayDraftInput)
	if err != nil {
		return actions.Fail(r, http.StatusBadGateway, err.Error())
	}
	return forms.Ok(r, map[string]any{"preview": preview})
}

func createDraft(r *web.Request, admin *access.Admin) *web.Response {
	input, refusal := draftFields(forms.Values(r))
	if refusal != nil {
		return actions.Refuse(r, refusal)
	}
	input.ActorID = admin.ID
	entry := actions.Entry{
		Admin:  admin,
		Action: "giveaway_create",
		Target: input.Title,
		Detail: fmt.Sprintf("%d×%d", input.WinnerCount, input.PrizeMonths),
	}
	return actions.Audited(r, entry, func(ctx context.Context) (services.GiveawayWire, error) {
		return services.From(ctx).GiveawayCreate(ctx, input)
	}, func(created services.GiveawayWire) *web.Response {
		return actions.Ok(r, actions.Text(r, "admin.giveaway.draftCreated", nil), map[string]any{"giveaway": created})
	})
}
