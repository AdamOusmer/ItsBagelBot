// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package settings

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/httpclient"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/console/platform/cookies"
	"ItsBagelBot/web/console/platform/oauth"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	nightbotAuthorizeURL = "https://api.nightbot.tv/oauth2/authorize"
	nightbotTokenURL     = "https://api.nightbot.tv/oauth2/token"
	nightbotScopes       = "commands timers"

	nightbotStateCookie  = "nb_oauth_state"
	nightbotTokenCookie  = "nb_import_token"
	nightbotReturnCookie = "nb_import_return"
	nightbotStatePath    = "/settings/import"
	nightbotTokenTTL     = 900 * time.Second
	nightbotExchangeTime = 10 * time.Second
	nightbotStateBytes   = 16

	importWizard  = "/settings/import?source=nightbot"
	welcomeWizard = "/welcome?import=1&source=nightbot"
)

func nightbotAuthURL(app services.NightbotApp, state string) string {
	query := url.Values{
		"response_type": {"code"}, "client_id": {app.ClientID}, "redirect_uri": {app.RedirectURI},
		"scope": {nightbotScopes}, "state": {state},
	}
	return nightbotAuthorizeURL + "?" + query.Encode()
}

func nightbotExchange(ctx context.Context, app services.NightbotApp, code string) (string, error) {
	form := url.Values{
		"client_id": {app.ClientID}, "client_secret": {app.ClientSecret}, "grant_type": {"authorization_code"},
		"redirect_uri": {app.RedirectURI}, "code": {code},
	}
	res, err := httpclient.Form(form).AcceptJSON().Timeout(nightbotExchangeTime).Post(ctx, nightbotTokenURL)
	if err != nil {
		return "", err
	}
	if !res.Successful() {
		return "", fmt.Errorf("nightbot token endpoint returned %d", res.Status)
	}
	doc, err := res.JSON[map[string]any]()
	if err != nil {
		return "", err
	}
	if token, _ := doc["access_token"].(string); token != "" {
		return token, nil
	}
	return "", errors.New("nightbot token response carried no access_token")
}

func scoped(cookie *http.Cookie, path string) *http.Cookie {
	cookie.Path = path
	return cookie
}

func importOwner(r *web.Request) bool { return session.HasOwnerAccess(session.Current(r)) }

func wizardPath(welcome bool) string {
	if welcome {
		return welcomeWizard
	}
	return importWizard
}

func nightbotConnect(r *web.Request) *web.Response {
	if !importOwner(r) {
		return redirectHome()
	}
	welcome := r.URL.Query().Get("return") == "welcome"
	wizard := wizardPath(welcome)
	app := services.From(r.Context()).Config.Nightbot
	if !app.Configured() {
		return web.Redirect(wizard + "&e=nb_config").WithStatus(http.StatusFound)
	}
	state := oauth.RandomToken(nightbotStateBytes)
	res := web.Redirect(nightbotAuthURL(app, state)).WithStatus(http.StatusFound).
		WithCookie(scoped(oauth.StateCookie(nightbotStateCookie, state, session.Current(r).UserID), nightbotStatePath))
	if welcome {
		return res.WithCookie(scoped(cookie.New(nightbotReturnCookie, "welcome", cookies.StateTTL), nightbotStatePath))
	}
	return res.WithCookie(scoped(cookie.Forget(nightbotReturnCookie), nightbotStatePath))
}

func nightbotCallback(r *web.Request) *web.Response {
	if !importOwner(r) {
		return redirectHome()
	}
	wizard := wizardPath(r.CookieValue(nightbotReturnCookie) == "welcome")
	res := func(target string) *web.Response {
		return web.Redirect(target).WithStatus(http.StatusFound).
			WithCookie(scoped(cookie.Forget(nightbotStateCookie), nightbotStatePath)).
			WithCookie(scoped(cookie.Forget(nightbotReturnCookie), nightbotStatePath))
	}
	failed := res(wizard + "&e=nb_oauth")
	query, userID := r.URL.Query(), session.Current(r).UserID
	startedBy, ok := oauth.MatchState(query.Get("state"), r.CookieValue(nightbotStateCookie))
	if !ok || startedBy != userID {
		return failed
	}
	app := services.From(r.Context()).Config.Nightbot
	code := query.Get("code")
	if code == "" || !app.Configured() {
		return failed
	}
	token, err := nightbotExchange(r.Context(), app, code)
	if err != nil {
		services.From(r.Context()).Log.Error("[nightbot-callback] code exchange failed", zap.Error(err))
		return failed
	}
	return res(wizard).WithCookie(cookie.New(nightbotTokenCookie, userID+":"+token, nightbotTokenTTL))
}
