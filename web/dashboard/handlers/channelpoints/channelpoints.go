// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package channelpoints

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	domainrpc "ItsBagelBot/internal/domain/rpc"
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/platform/gate"
	"ItsBagelBot/web/dashboard/services"
)

const (
	module        = catalog.ModChannelpoints
	invalidReward = "Invalid reward."
)

type rewardSave func(*services.Services, context.Context, string, services.Reward) (services.RewardResult, error)

type mutation struct {
	run     commands.ModuleMutation
	invalid string
}

var mutations = map[string]mutation{
	"create":     {saveMutation((*services.Services).CreateReward, false), invalidReward},
	"update":     {saveMutation((*services.Services).UpdateReward, true), invalidReward},
	"delete":     {deleteMutation, "Missing reward id."},
	"toggle":     {toggleMutation, invalidReward},
	"visibility": {visibilityMutation, invalidReward},
}

var visibilityValues = map[string]bool{"true": true, "false": false}

var actions = func() map[string]func(*web.Request) *web.Response {
	built := make(map[string]func(*web.Request) *web.Response, len(mutations))
	for name, m := range mutations {
		built[name] = commands.ModuleAction(module, name, m.run, commands.ModuleActionOpts{Invalid: m.invalid})
	}
	return built
}()

func Register(r *routing.Router, _ *services.Services) {
	r.Get("/channelpoints", Show)
	r.Post("/channelpoints", Action)
}

func Show(r *web.Request) *web.Response {
	cur := session.Current(r)
	if denied := gate.GateModulePage(cur, module); denied != nil {
		return denied
	}
	if cur == nil {
		return web.Redirect("/login")
	}
	view, err := services.From(r.Context()).ReadLiveRewards(r.Context(), cur.EffectiveID())
	if err != nil {
		return inertia.Render("Channelpoints", inertia.Props{"enabled": false, "rewards": []services.Reward{}, "degraded": true})
	}
	return inertia.Render("Channelpoints", inertia.Props{"enabled": view.Enabled, "rewards": view.Rewards})
}

func Action(r *web.Request) *web.Response {
	name := forms.ActionName(r)
	handle, ok := actions[name]
	if !ok {
		return forms.UnknownAction(name)
	}
	return handle(r)
}

func done(result services.RewardResult, detail string) commands.ModuleOutcome {
	if result.Failure == nil {
		return commands.ModuleOutcome{Detail: detail}
	}
	status, body := result.Failure.Refusal()
	return commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{Status: status, Data: body}}
}

func speechRefusal(ctx context.Context, svc *services.Services, userID string, draft services.Reward) *commands.ModuleOutcome {
	if draft.Action != "speak" || gate.AccountPremium(ctx, svc, userID) {
		return nil
	}
	body := map[string]any{"ok": false, "code": "premium_required"}
	return &commands.ModuleOutcome{Refusal: &commands.ModuleRefusal{Status: http.StatusForbidden, Data: body}}
}

func draftAccepted(draft services.Reward, parsed, needsID bool) bool {
	return parsed && (!needsID || draft.ID != "")
}

func saveMutation(save rewardSave, needsID bool) commands.ModuleMutation {
	return func(call commands.ModuleCall) (commands.ModuleOutcome, error) {
		draft, parsed, err := parseRewardForm(call.Form)
		if err != nil || !draftAccepted(draft, parsed, needsID) {
			return commands.ModuleOutcome{Invalid: true}, err
		}
		ctx := call.Request.Context()
		svc := services.From(ctx)
		if refused := speechRefusal(ctx, svc, call.UserID, draft); refused != nil {
			return *refused, nil
		}
		result, err := save(svc, ctx, call.UserID, draft)
		if err != nil {
			return commands.ModuleOutcome{}, err
		}
		return done(result, draft.Title), nil
	}
}

func deleteMutation(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	id := call.Form.Text("id")
	if id == "" {
		return commands.ModuleOutcome{Invalid: true}, nil
	}
	ctx := call.Request.Context()
	result, err := services.From(ctx).DeleteReward(ctx, call.UserID, services.RewardID(id))
	if err != nil {
		return commands.ModuleOutcome{}, err
	}
	return done(result, id), nil
}

func parseVisibility(form forms.Form) (services.RewardID, bool, bool) {
	id := form.Text("id")
	visible, known := visibilityValues[form.Text("is_enabled")]
	targeted := known && id != ""
	return services.RewardID(id), visible, targeted && form.Text("reward") == ""
}

func visibilityMutation(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	id, visible, ok := parseVisibility(call.Form)
	if !ok {
		return commands.ModuleOutcome{Invalid: true}, nil
	}
	ctx := call.Request.Context()
	svc := services.From(ctx)
	view, err := svc.RewardsForEditing(ctx, call.UserID)
	if err != nil {
		return commands.ModuleOutcome{}, err
	}
	target, found := view.FindReward(id)
	if !found {
		return done(services.RewardResult{Failure: &services.RewardFailure{Code: domainrpc.CodeNotFound}}, string(id)), nil
	}
	target.IsEnabled = visible
	if visible {
		if refused := speechRefusal(ctx, svc, call.UserID, target); refused != nil {
			return *refused, nil
		}
	}
	result, err := svc.SetRewardVisibility(ctx, call.UserID, view, target)
	return done(result, string(id)), err
}

func toggleMutation(call commands.ModuleCall) (commands.ModuleOutcome, error) {
	enabled := call.Form.Checked("is_enabled")
	ctx := call.Request.Context()
	if _, err := services.From(ctx).SetModuleEnabled(ctx, call.UserID, module, enabled); err != nil {
		return commands.ModuleOutcome{}, err
	}
	return commands.ModuleOutcome{Detail: strconv.FormatBool(enabled)}, nil
}
