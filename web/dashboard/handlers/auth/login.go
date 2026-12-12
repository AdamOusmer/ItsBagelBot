// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"cmp"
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
	stateBytes = 32
	nonceBytes = 16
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

func skipAuthorize(current *session.Session, reauthID, pendingDelegation string) bool {
	return current != nil && reauthID == "" && pendingDelegation == ""
}

func Login(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	query := r.URL.Query()
	next := safeNextPath(query.Get("next"))
	current := session.Current(r)
	var reauthID string
	if query.Get("reauth") == "1" && session.IsSelfSignIn(current) {
		reauthID = current.UserID
	}
	if skipAuthorize(current, reauthID, r.CookieValue(cookies.PendingDelegation)) {
		return web.Redirect(cmp.Or(next, "/"))
	}
	state, nonce, via := oauth.RandomToken(stateBytes), oauth.RandomToken(nonceBytes), loginVia(r)
	twitch := client(svc)
	twitch.ForceVerify = reauthID != ""
	target := twitch.AuthorizeURL(state+"."+via, nonce, kit.TwitchScopes(svc.Config.LoginScopes))
	res := web.Redirect(target).
		WithCookie(oauth.StateCookie(cookies.OAuthState, state, reauthID)).
		WithCookie(cookie.New(cookies.OAuthNonce, nonce, cookies.StateTTL))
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
