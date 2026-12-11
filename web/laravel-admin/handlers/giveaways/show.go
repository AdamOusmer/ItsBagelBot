// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package giveaways

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"ItsBagelBot/pkg/importer"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/handlers/engagement"
	"ItsBagelBot/web/laravel-admin/services"
)

func campaignAlerts(detail *services.GiveawayDetailWire, rows []services.GiveawayAlertWire) []services.GiveawayAlertWire {
	owned := make(map[string]bool, len(detail.Winners))
	for _, winner := range detail.Winners {
		owned[winner.ID] = true
	}
	matched := make([]services.GiveawayAlertWire, 0, len(rows))
	for _, row := range rows {
		if owned[row.AwardID] {
			matched = append(matched, row)
		}
	}
	return matched
}

func alertsFor(detail *services.GiveawayDetailWire, actorID string) any {
	if detail == nil {
		return nil
	}
	return inertia.Defer(func(ctx context.Context) ([]services.GiveawayAlertWire, error) {
		rows, err := services.From(ctx).GiveawayAlerts(ctx, actorID)
		if err != nil {
			return nil, nil
		}
		return campaignAlerts(detail, rows), nil
	})
}

func showDetail(r *web.Request) *web.Response {
	return engagement.Page(r, access.GiveawaysManage, func(admin *access.Admin) *web.Response {
		id := r.PathValue("id")
		detail, _ := services.From(r.Context()).GiveawayGet(r.Context(), services.GiveawayRef{ActorID: admin.ID, CampaignID: id})
		return inertia.Render("Admin/Giveaways/Show", inertia.Props{"id": id, "giveaway": detail, "alerts": alertsFor(detail, admin.ID)})
	})
}

func detailAction(r *web.Request) *web.Response {
	return engagement.Dispatch(r, map[string]engagement.Action{
		"preview": {Key: access.GiveawaysManage, Run: previewCampaign},
		"freeze":  {Key: access.GiveawaysManage, Run: operation{name: "freeze", needsDigest: true, notice: "admin.giveaway.snapshotFrozen", run: (*services.Services).GiveawayFreeze}.handle},
		"draw":    {Key: access.GiveawaysManage, Run: operation{name: "draw", notice: "admin.giveaway.drawCommitted", run: (*services.Services).GiveawayDraw}.handle},
		"include": {Key: access.GiveawaysManage, Run: inclusion(true)},
		"exclude": {Key: access.GiveawaysManage, Run: inclusion(false)},
		"retry":   {Key: access.GiveawaysManage, Run: retryAward},
	})
}

func previewCampaign(r *web.Request, admin *access.Admin) *web.Response {
	ref := services.GiveawayRef{ActorID: admin.ID, CampaignID: r.PathValue("id")}
	preview, err := services.From(r.Context()).GiveawayPreviewCampaign(r.Context(), ref)
	if err != nil {
		return actions.Fail(r, http.StatusBadGateway, err.Error())
	}
	return forms.Ok(r, map[string]any{"preview": preview})
}

type operation struct {
	name        string
	notice      string
	needsDigest bool
	run         func(*services.Services, context.Context, services.GiveawayOperation) error
}

func operationFields(form map[string]string) (uint64, string, bool) {
	version, ok := engagement.SafeInt(form["expected_version"])
	key := importer.TrimJS(form["idempotency_key"])
	return uint64(version), key, ok && version >= 1 && key != ""
}

func (o operation) handle(r *web.Request, admin *access.Admin) *web.Response {
	form := forms.Values(r)
	digest := importer.TrimJS(form["pool_digest"])
	if o.needsDigest && digest == "" {
		return actions.Fail(r, http.StatusBadRequest, actions.Text(r, "admin.giveaway.poolDigestRequired", nil))
	}
	version, key, ok := operationFields(form)
	if !ok {
		return actions.Fail(r, http.StatusBadRequest, actions.Text(r, "admin.giveaway.operationRequired", nil))
	}
	target := r.PathValue("id")
	input := services.GiveawayOperation{
		GiveawayRef: services.GiveawayRef{ActorID: admin.ID, CampaignID: target},
		PoolDigest:  digest, IdempotencyKey: key, ExpectedVersion: version,
	}
	entry := actions.Entry{Admin: admin, Action: "giveaway_" + o.name, Target: target}
	return actions.Audited(r, entry, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, o.run(services.From(ctx), ctx, input)
	}, func(struct{}) *web.Response {
		return actions.Ok(r, actions.Text(r, o.notice, nil), nil)
	})
}

func inclusion(include bool) func(*web.Request, *access.Admin) *web.Response {
	name := "giveaway_exclude"
	if include {
		name = "giveaway_include"
	}
	return func(r *web.Request, admin *access.Admin) *web.Response {
		userID := importer.TrimJS(forms.Values(r)["user_id"])
		parsed, err := strconv.ParseUint(userID, 10, 64)
		if !digitsOnly.MatchString(userID) || err != nil {
			return actions.Fail(r, http.StatusBadRequest, actions.Text(r, "admin.giveaway.userIdRequired", nil))
		}
		target := r.PathValue("id")
		input := services.GiveawayInclusionInput{
			GiveawayRef: services.GiveawayRef{ActorID: admin.ID, CampaignID: target}, UserID: parsed, Include: include,
		}
		entry := actions.Entry{Admin: admin, Action: name, Target: target, Detail: userID}
		return actions.Audited(r, entry, func(ctx context.Context) (services.GiveawayPreviewWire, error) {
			return services.From(ctx).GiveawayInclusion(ctx, input)
		}, func(preview services.GiveawayPreviewWire) *web.Response {
			return forms.Ok(r, map[string]any{"preview": preview})
		})
	}
}

func retryAward(r *web.Request, admin *access.Admin) *web.Response {
	awardID := importer.TrimJS(forms.Values(r)["award_id"])
	if awardID == "" {
		return actions.Fail(r, http.StatusBadRequest, actions.Text(r, "admin.giveaway.awardIdRequired", nil))
	}
	entry := actions.Entry{Admin: admin, Action: "giveaway_retry", Target: awardID}
	return actions.Audited(r, entry, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, services.From(ctx).GiveawayRetry(ctx, services.GiveawayRetryInput{ActorID: admin.ID, AwardID: awardID})
	}, func(struct{}) *web.Response {
		return actions.Ok(r, actions.Text(r, "admin.giveaway.retryQueued", nil), nil)
	})
}
