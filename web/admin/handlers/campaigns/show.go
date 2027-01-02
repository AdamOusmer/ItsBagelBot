// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package campaigns

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/rpc"

	"ItsBagelBot/web/admin/access"
	"ItsBagelBot/web/admin/actions"
	"ItsBagelBot/web/admin/handlers/engagement"
	"ItsBagelBot/web/admin/services"
)

var failureKeys = map[rpc.Code]string{
	rpc.CodeUnavailable: "admin.campaigns.senderUnavailable",
	rpc.CodeConflict:    "admin.campaigns.stateConflict",
	rpc.CodeInvalid:     "admin.campaigns.invalidCampaign",
	rpc.CodeNotFound:    "admin.campaigns.notFound",
}

func campaignID(raw string) (int64, bool) {
	id, ok := engagement.SafeInt(raw)
	return id, ok && id > 0
}

func readable(r *web.Request, failure error) error {
	if key, mapped := failureKeys[rpc.CodeOf(failure)]; mapped {
		return errors.New(actions.Text(r, key, nil))
	}
	return failure
}

func showCampaign(r *web.Request) *web.Response {
	return engagement.Page(r, access.CampaignsManage, func(admin *access.Admin) *web.Response {
		id, ok := campaignID(r.PathValue("id"))
		if !ok {
			return web.Abort(http.StatusNotFound)
		}
		ref := services.CampaignRef{ActorID: admin.ID, ID: id}
		var campaign *usersrpc.CampaignView
		if found, err := services.From(r.Context()).CampaignGet(r.Context(), ref); err == nil {
			campaign = &found
		}
		return inertia.Render("Admin/Campaigns/Show", inertia.Props{
			"id":         id,
			"campaign":   campaign,
			"audience":   audienceFor(campaign, ref),
			"canApprove": access.Allows(admin.Role, access.CampaignsApprove),
		})
	})
}

func audienceFor(campaign *usersrpc.CampaignView, ref services.CampaignRef) any {
	if campaign == nil {
		return nil
	}
	return inertia.Defer(func(ctx context.Context) (*services.CampaignAudience, error) {
		audience, err := services.From(ctx).CampaignAudience(ctx, ref)
		if err != nil {
			return nil, nil
		}
		return &audience, nil
	})
}

func campaignAction(r *web.Request) *web.Response {
	return engagement.Dispatch(r, map[string]engagement.Action{
		"save":    {Key: access.CampaignsManage, Run: saveCampaign},
		"test":    {Key: access.CampaignsManage, Run: operate{kind: "test", op: services.CampaignTest, notice: "admin.campaigns.testSent"}.handle},
		"approve": {Key: access.CampaignsApprove, Run: operate{kind: "approve", op: services.CampaignApprove, notice: "admin.campaigns.approved", pinned: true}.handle},
		"pause":   {Key: access.CampaignsManage, Run: operate{kind: "pause", op: services.CampaignPause, notice: "admin.campaigns.paused"}.handle},
		"resume":  {Key: access.CampaignsManage, Run: operate{kind: "resume", op: services.CampaignResume, notice: "admin.campaigns.resumed"}.handle},
	})
}

type operate struct {
	kind   string
	notice string
	op     services.CampaignOp
	pinned bool
}

func reviewedRevision(form map[string]string) (int64, bool) {
	revision, ok := engagement.SafeInt(form["revision"])
	return revision, ok && revision > 0
}

func (o operate) handle(r *web.Request, admin *access.Admin) *web.Response {
	id, ok := campaignID(r.PathValue("id"))
	if !ok {
		return actions.Refuse(r, actions.BadRequest("campaign id required"))
	}
	var revision int64
	if o.pinned {
		if revision, ok = reviewedRevision(forms.Values(r)); !ok {
			return actions.Refuse(r, actions.BadRequest("campaign revision required"))
		}
	}
	ref := services.CampaignRef{ActorID: admin.ID, ID: id, Revision: revision}
	entry := actions.Entry{Admin: admin, Action: "campaign_" + o.kind, Target: r.PathValue("id")}
	return actions.Audited(r, entry, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, readable(r, services.From(ctx).CampaignOperate(ctx, o.op, ref))
	}, func(struct{}) *web.Response {
		return actions.Ok(r, actions.Text(r, o.notice, nil), nil)
	})
}

func saveCampaign(r *web.Request, admin *access.Admin) *web.Response {
	id, ok := campaignID(r.PathValue("id"))
	if !ok {
		return actions.Refuse(r, actions.BadRequest("campaign id required"))
	}
	values := forms.Values(r)
	revision, ok := reviewedRevision(values)
	if !ok {
		return actions.Refuse(r, actions.BadRequest("campaign revision required"))
	}
	draft, refusal := parseDraft(values)
	if refusal != nil {
		return actions.Refuse(r, refusal)
	}
	entry := actions.Entry{Admin: admin, Action: "campaign_save", Target: r.PathValue("id")}
	return actions.Audited(r, entry, func(ctx context.Context) (struct{}, error) {
		_, err := services.From(ctx).CampaignSave(ctx, services.CampaignDraft{ActorID: admin.ID, ID: id, Revision: revision, Name: draft.Name, Content: draft.Content})
		return struct{}{}, readable(r, err)
	}, func(struct{}) *web.Response {
		return actions.Ok(r, actions.Text(r, "admin.campaigns.saved", nil), nil)
	})
}
