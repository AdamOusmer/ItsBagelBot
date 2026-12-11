// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"errors"

	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/oauth"
)

const (
	stateBytes = 32
	nonceBytes = 16
)

type flow struct{ stateCookie, nonceCookie string }

var (
	loginFlow = flow{stateCookie: cookies.OAuthState, nonceCookie: cookies.OAuthNonce}
	botFlow   = flow{stateCookie: "bot_oauth_state", nonceCookie: "bot_oauth_nonce"}
)

func (f flow) authorize(client oauth.Client, scopes []string) *web.Response {
	state, nonce := oauth.RandomToken(stateBytes), oauth.RandomToken(nonceBytes)
	return web.Redirect(client.AuthorizeURL(state, nonce, scopes)).
		WithCookie(cookie.New(f.stateCookie, state, cookies.StateTTL)).
		WithCookie(cookie.New(f.nonceCookie, nonce, cookies.StateTTL))
}

func (f flow) clear(res *web.Response) *web.Response {
	return res.WithoutCookie(f.stateCookie).WithoutCookie(f.nonceCookie)
}

type handshake struct{ code, state, stored, nonce string }

func (f flow) read(r *web.Request) handshake {
	query := r.URL.Query()
	return handshake{
		code:   query.Get("code"),
		state:  query.Get("state"),
		stored: r.CookieValue(f.stateCookie),
		nonce:  r.CookieValue(f.nonceCookie),
	}
}

func (h handshake) valid() bool {
	return h.code != "" && h.nonce != "" && h.state != "" && h.state == h.stored
}

func exchangeFailure(err error, protocol, claims *web.Response) *web.Response {
	switch {
	case errors.Is(err, oauth.ErrProtocol):
		return protocol
	case errors.Is(err, oauth.ErrClaims):
		return claims
	}
	return web.Fail(err)
}
