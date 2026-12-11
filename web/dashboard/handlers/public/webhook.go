// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/handlers/public/resend"
	"ItsBagelBot/web/dashboard/platform/svix"
	"ItsBagelBot/web/dashboard/services"
)

func apply(ctx context.Context, svc *services.Services, plan resend.Plan) error {
	for _, suppression := range plan.Suppressions {
		if err := svc.SuppressAddress(ctx, suppression.Email, suppression.Reason); err != nil {
			return err
		}
	}
	if plan.Delivery != nil {
		return svc.RecordDelivery(ctx, plan.Delivery.ResendID, plan.Delivery.Event)
	}
	return nil
}

func verifySignature() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		secret := services.From(r.Context()).Config.ResendWebhookSecret
		if secret == "" {
			return web.Text("Webhook not configured").WithStatus(http.StatusServiceUnavailable)
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, webhookMaxBody+1))
		if err != nil || len(raw) > webhookMaxBody {
			return web.Text("Payload too large").WithStatus(http.StatusRequestEntityTooLarge)
		}
		if !svix.Verify(svix.Delivery{Secret: secret, Headers: r.Header, Body: string(raw)}) {
			return web.Text("Invalid signature").WithStatus(http.StatusUnauthorized)
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		return next(r)
	})
}

func resendWebhook(r *web.Request) *web.Response {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Text("Invalid payload").WithStatus(http.StatusBadRequest)
	}
	event, ok := resend.Parse(string(raw))
	if !ok {
		return web.Text("Invalid payload").WithStatus(http.StatusBadRequest)
	}
	svc := services.From(r.Context())
	if err := apply(r.Context(), svc, resend.PlanFor(event)); err != nil {
		svc.Log.Error("[resend-webhook] apply failed", zap.String("type", event.Type), zap.Error(err))
		return web.Text("Unavailable").WithStatus(http.StatusInternalServerError)
	}
	return web.Text("ok")
}
