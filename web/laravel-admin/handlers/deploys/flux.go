// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploys

import (
	"context"

	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/forms"

	"ItsBagelBot/web/laravel-admin/access"
	"ItsBagelBot/web/laravel-admin/actions"
	"ItsBagelBot/web/laravel-admin/services"
)

type fluxVerb struct {
	action string
	target func(deployForm) string
	call   func(context.Context, *services.Services, deployForm) error
}

func tierTarget(form deployForm) string { return form.Tier }

func serviceTarget(form deployForm) string { return form.Service }

func pinTarget(form deployForm) string { return form.Service + ":" + form.Tag }

func suspendTier(suspend bool) func(context.Context, *services.Services, deployForm) error {
	return func(ctx context.Context, svc *services.Services, form deployForm) error {
		return svc.SuspendTier(ctx, form.Tier, suspend)
	}
}

var fluxVerbs = map[string]fluxVerb{
	"fluxSync": {"flux_sync", tierTarget, func(ctx context.Context, svc *services.Services, form deployForm) error {
		return svc.ReconcileTier(ctx, form.Tier)
	}},
	"fluxPause":  {"flux_pause", tierTarget, suspendTier(true)},
	"fluxResume": {"flux_resume", tierTarget, suspendTier(false)},
	"fluxPin": {"flux_pin", pinTarget, func(ctx context.Context, svc *services.Services, form deployForm) error {
		return svc.PinImage(ctx, form.Service, form.Tag)
	}},
	"fluxUnpin": {"flux_unpin", serviceTarget, func(ctx context.Context, svc *services.Services, form deployForm) error {
		return svc.UnpinImage(ctx, form.Service)
	}},
}

func fluxStep(verb fluxVerb) step {
	return func(r *web.Request, admin *access.Admin, form deployForm) *web.Response {
		svc := services.From(r.Context())
		line := services.AuditLine{Action: verb.action, Target: verb.target(form)}
		err := verb.call(context.WithoutCancel(r.Context()), svc, form)
		line.OK = err == nil
		if err != nil {
			line.Error = err.Error()
		}
		actions.Record(r, admin, line)
		if err != nil {
			return deployFailure(r, err)
		}
		return forms.Ok(r, map[string]any{"flux": svc.ReadDeployFlux(r.Context())})
	}
}
