// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package delegate

import (
	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

func Accept(r *web.Request) *web.Response {
	token := r.URL.Query().Get("t")
	if token == "" {
		return web.Redirect("/login?e=link")
	}
	view, err := services.From(r.Context()).DelegationGet(r.Context(), token)
	if err != nil {
		return web.Fail(err)
	}
	if view == nil || view.Consumed {
		return web.Redirect("/login?e=link")
	}
	return web.Redirect(kit.TwitchLoginPath).WithCookie(cookie.New(cookies.PendingDelegation, token, cookies.StateTTL))
}

func Enter(r *web.Request) *web.Response {
	current := session.Current(r)
	if !session.IsSelfSignIn(current) {
		return web.Redirect("/login")
	}
	owner := r.URL.Query().Get("owner")
	if owner == "" {
		return web.Redirect("/settings?e=access")
	}
	grant, err := services.From(r.Context()).FindGrant(r.Context(), current.UserID, owner)
	if err != nil {
		return web.Redirect("/settings?e=accessretry")
	}
	if grant == nil {
		return web.Redirect("/settings?e=access")
	}
	entered := *current
	entered.Role = session.RoleStreamer
	entered.DelegateOf, entered.DelegateLogin, entered.Sections = grant.OwnerUserID, grant.OwnerLogin, grant.Sections
	session.Put(r, entered)
	if len(grant.Sections) > 0 {
		return web.Redirect("/" + grant.Sections[0])
	}
	return web.Redirect("/")
}

func Exit(r *web.Request) *web.Response {
	if current := session.Current(r); current != nil && !session.HasOwnerAccess(current) {
		own := session.Session{
			UserID: current.UserID, Login: current.Login, DisplayName: current.DisplayName, Role: session.RoleStreamer,
			Scopes: current.Scopes, SID: current.SID, IssuedAt: current.IssuedAt, ExpiresAt: current.ExpiresAt,
		}
		session.Put(r, own)
	}
	return web.Redirect("/")
}
