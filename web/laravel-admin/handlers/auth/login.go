// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"go.laravel.com/web"

	"ItsBagelBot/web/laravel/platform/session"

	"ItsBagelBot/web/laravel-admin/services"
)

type loginFailure string

const (
	failState  loginFailure = "state"
	failOAuth  loginFailure = "oauth"
	failDenied loginFailure = "denied"
)

func reject(reason loginFailure) *web.Response {
	return web.Redirect("/login?e=" + string(reason))
}

func login(r *web.Request) *web.Response {
	client, err := services.From(r.Context()).LoginClient()
	if err != nil {
		return web.Fail(err)
	}
	return loginFlow.authorize(client, services.LoginScopes)
}

func callback(r *web.Request) *web.Response {
	return loginFlow.clear(completeLogin(r))
}

func completeLogin(r *web.Request) *web.Response {
	handshake := loginFlow.read(r)
	if !handshake.valid() {
		return reject(failState)
	}
	ctx, svc := r.Context(), services.From(r.Context())
	client, err := svc.LoginClient()
	if err != nil {
		return web.Fail(err)
	}
	tokens, err := client.Exchange(ctx, handshake.code, handshake.nonce)
	if err != nil {
		return exchangeFailure(err, reject(failOAuth), reject(failState))
	}
	account := client.ReadAccount(ctx, tokens)
	if account == nil {
		return reject(failOAuth)
	}
	who := services.Identity{UserID: tokens.Claims.Sub, Login: account.Login, DisplayName: account.DisplayName}
	check, err := svc.AdminCheck(ctx, who)
	if err != nil {
		return web.Fail(err)
	}
	if !check.Admin {
		return reject(failDenied)
	}
	session.Start(r, session.New(session.Session{
		UserID: who.UserID, Login: who.Login, DisplayName: who.DisplayName, Role: session.RoleStreamer,
	}, session.TTL))
	return web.Redirect("/")
}
