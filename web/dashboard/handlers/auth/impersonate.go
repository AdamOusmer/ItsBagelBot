// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"time"

	"go.laravel.com/web"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	pkgvalkey "ItsBagelBot/pkg/valkey"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/impersonation"
	"ItsBagelBot/web/console/platform/oauth"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const sidBytes = 16

func remaining(s *session.Session) time.Duration {
	return max(time.Second, time.Until(time.Unix(s.ExpiresAt, 0)))
}

func Impersonate(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	payload := impersonation.Verify(r.URL.Query().Get("t"), svc.Config.ImpersonationPublicKey, time.Now())
	if payload == nil {
		return web.Redirect("/login?e=imp")
	}
	span := trace.SpanFromContext(r.Context())
	won, err := pkgvalkey.ClaimOnce(r.Context(), svc.Valkey, "viewas:jti:"+payload.JTI, impersonation.JTIClaimTTL)
	if err != nil {
		span.SetAttributes(attribute.String("viewas.claim", "unavailable"))
	} else if !won {
		span.SetAttributes(attribute.String("viewas.claim", "replayed"))
		return web.Redirect("/login?e=imp")
	}
	started := session.New(session.Session{
		UserID: payload.Sub, Login: payload.Login, DisplayName: payload.DisplayName,
		SID: oauth.RandomToken(sidBytes), Role: session.RoleStreamer,
	}, session.ImpersonationTTL)
	started.ImpersonatorID, started.ImpersonatorLogin = payload.ByID, payload.ByLogin
	started.IssuedAt = payload.Iat
	if svc.Revocations.IsRevoked(r.Context(), started) {
		return web.Redirect("/login?e=imp")
	}
	span.SetAttributes(attribute.Bool("viewas.started", true))
	session.Start(r, started)
	return web.Redirect("/").WithCookie(kit.NewLocaleCookie(r, string(kit.DefaultLocale)))
}
