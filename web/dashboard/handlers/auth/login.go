// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"strings"

	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/oauth"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	stateBytes   = 32
	nonceBytes   = 16
	reauthReturn = "reauth:"
)

func client(svc *services.Services) oauth.Client {
	cfg := svc.Config
	return oauth.Client{ID: cfg.TwitchClientID, Secret: cfg.TwitchClientSecret, RedirectURI: cfg.TwitchRedirectURI}
}

func safeNextPath(value string) string {
	path := kit.SafeReturnPath(value)
	pathname, _, _ := strings.Cut(strings.SplitN(path, "#", 2)[0], "?")
	if pathname == "/login" || strings.HasPrefix(pathname, "/auth/") {
		return ""
	}
	return path
}

func loginVia(r *web.Request) string {
	if via := r.URL.Query().Get(kit.ViaParam); kit.IsVia(via) {
		return via
	}
	return "none"
}

func splitState(returned string) (state, via string) {
	at := strings.LastIndex(returned, ".")
	if at < 0 || !kit.IsVia(returned[at+1:]) {
		return returned, "none"
	}
	return returned[:at], returned[at+1:]
}

func skipAuthorize(r *web.Request) bool {
	pendingDelegation := r.CookieValue(cookies.PendingDelegation)
	return session.Current(r) != nil && pendingDelegation == "" && r.URL.Query().Get("reauth") != "1"
}

func loginReturn(r *web.Request) (string, bool) {
	path, reauth := strings.CutPrefix(r.CookieValue(cookies.LoginNext), reauthReturn)
	return safeNextPath(path), reauth
}

func Login(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	query := r.URL.Query()
	next := safeNextPath(query.Get("next"))
	if skipAuthorize(r) {
		if next == "" {
			next = "/"
		}
		return web.Redirect(next)
	}
	state, nonce, via := oauth.RandomToken(stateBytes), oauth.RandomToken(nonceBytes), loginVia(r)
	twitch := client(svc)
	twitch.ForceVerify = query.Get("reauth") == "1"
	target := twitch.AuthorizeURL(state+"."+via, nonce, kit.TwitchScopes(svc.Config.LoginScopes))
	res := web.Redirect(target).
		WithCookie(cookie.New(cookies.OAuthState, state, cookies.StateTTL)).
		WithCookie(cookie.New(cookies.OAuthNonce, nonce, cookies.StateTTL))
	if twitch.ForceVerify {
		next = reauthReturn + next
	}
	if next != "" {
		res = res.WithCookie(cookie.New(cookies.LoginNext, next, cookies.StateTTL))
	} else {
		res = res.WithoutCookie(cookies.LoginNext)
	}
	svc.Count("auth.login", "started")
	svc.Count("signup.via", via, "started")
	return res
}

func Logout(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	if current := session.Current(r); current != nil && current.SID != "" {
		svc.Revocations.Revoke(r.Context(), current.SID, remaining(current))
	}
	r.Session().Invalidate()
	return web.Redirect("/login")
}
