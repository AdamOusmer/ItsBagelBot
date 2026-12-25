// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	usersrpc "ItsBagelBot/internal/domain/rpc/users"

	"ItsBagelBot/web/console/kit"
	"ItsBagelBot/web/console/platform/forms"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	maxBodyBytes     = 4096
	badLinkMessage   = "This link is missing information or was altered and cannot be used."
	consentRateKey   = "oauth-desktop-consent:"
	tokenRateKeyBase = "oauth-desktop-token-key:"
)

var (
	consentLimit = rate.Per(20, time.Minute)
	tokenLimit   = rate.Per(10, time.Minute)
)

func overLimit(ctx context.Context, key string, limit rate.Limit) (time.Duration, bool) {
	_, err := rate.Attempt(ctx, key, limit)
	var refused *rate.TooManyAttemptsError
	if errors.As(err, &refused) {
		return refused.RetryAfter, true
	}
	return 0, false
}

func noStore(res *web.Response) *web.Response {
	return res.WithHeader("Cache-Control", "no-store").WithHeader("Pragma", "no-cache").
		WithHeader("Content-Type", "application/json; charset=utf-8")
}

type oauthBody struct {
	Error            services.OAuthError `json:"error"`
	ErrorDescription string              `json:"error_description,omitempty"`
}

func oauthFailure(status int, code services.OAuthError) *web.Response {
	return noStore(web.JSON(oauthBody{Error: code}).WithStatus(status))
}

func rateLimited(wait time.Duration) *web.Response {
	seconds := max(1, int(math.Ceil(wait.Seconds())))
	res := noStore(web.JSON(oauthBody{Error: services.OAuthInvalidRequest, ErrorDescription: "rate limited"}).WithStatus(http.StatusTooManyRequests))
	return res.WithHeader("Retry-After", strconv.Itoa(seconds))
}

func formContentType(r *web.Request) bool {
	base, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
	return strings.ToLower(strings.TrimSpace(base)) == "application/x-www-form-urlencoded"
}

func declaredLength(r *web.Request) int64 {
	header, _ := strconv.ParseInt(r.Header.Get("Content-Length"), 10, 64)
	return max(header, r.ContentLength)
}

func readForm(r *web.Request) (url.Values, bool) {
	if !formContentType(r) || declaredLength(r) > maxBodyBytes {
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
	if err != nil || len(body) > maxBodyBytes {
		return nil, false
	}
	form, _ := url.ParseQuery(string(body))
	return form, true
}

func tokenResponse(outcome services.TokenOutcome) *web.Response {
	if outcome.OK() {
		return noStore(web.JSON(outcome.Tokens))
	}
	status := http.StatusBadRequest
	if outcome.Error == services.OAuthServerError {
		status = http.StatusServiceUnavailable
	}
	return oauthFailure(status, outcome.Error)
}

func token(r *web.Request) *web.Response {
	form, ok := readForm(r)
	if !ok {
		return oauthFailure(http.StatusBadRequest, services.OAuthInvalidRequest)
	}
	request, refused := parseTokenRequest(form)
	if refused != "" {
		return oauthFailure(http.StatusBadRequest, refused)
	}
	if wait, over := overLimit(r.Context(), tokenRateKeyBase+request.rateKey(), tokenLimit); over {
		return rateLimited(wait)
	}
	svc := services.From(r.Context())
	if request.isCodeGrant() {
		return tokenResponse(svc.DeviceCodeExchange(r.Context(), usersrpc.DeviceExchangeRequest{
			Code: request.code, CodeVerifier: request.codeVerifier, RedirectURI: request.redirectURI,
		}))
	}
	return tokenResponse(svc.DeviceTokenRefresh(r.Context(), request.refreshToken))
}

func sessionRefusal(s *session.Session) string {
	switch {
	case s.Impersonating():
		return "impersonator"
	case !session.HasOwnerAccess(s):
		return "delegate"
	}
	return ""
}

func refusalProp(s *session.Session) any {
	if kind := sessionRefusal(s); kind != "" {
		return kind
	}
	return nil
}

func parseRefusal(parsed authorizeParse) *web.Response {
	switch {
	case parsed.fatal:
		return web.Abortf(http.StatusBadRequest, "%s", badLinkMessage)
	case !parsed.ok && parsed.state != "":
		return inertia.Location(callbackURL(parsed.redirectURI, "error", "invalid_request", "state", parsed.state))
	case !parsed.ok:
		return inertia.Location(callbackURL(parsed.redirectURI, "error", "invalid_request"))
	}
	return nil
}

func loginRedirect(r *web.Request) *web.Response {
	next := kit.SafeReturnPath(r.URL.RequestURI())
	if next == "" {
		return web.Redirect("/login")
	}
	return web.Redirect("/login?next=" + url.QueryEscape(next))
}

func authorizeShow(r *web.Request) *web.Response {
	parsed := parseAuthorizeParams(r.URL.Query())
	if refused := parseRefusal(parsed); refused != nil {
		return refused
	}
	current := session.Current(r)
	if current == nil {
		return loginRedirect(r)
	}
	return inertia.Render("OauthDesktopAuthorize", inertia.Props{
		"refusal": refusalProp(current),
		"request": parsed.request,
		"account": map[string]string{"login": current.Login, "displayName": current.DisplayName},
		"login":   current.Login,
	})
}

type authorizeFields struct {
	ResponseType        string `json:"response_type"`
	ClientID            string `json:"client_id"`
	RedirectURI         string `json:"redirect_uri"`
	CodeChallenge       string `json:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method"`
	State               string `json:"state"`
	DeviceName          string `json:"device_name"`
	Platform            string `json:"platform"`
}

func (f authorizeFields) values() url.Values {
	return url.Values{
		"response_type": {f.ResponseType}, "client_id": {f.ClientID}, "redirect_uri": {f.RedirectURI},
		"code_challenge": {f.CodeChallenge}, "code_challenge_method": {f.CodeChallengeMethod},
		"state": {f.State}, "device_name": {f.DeviceName}, "platform": {f.Platform},
	}
}

type decision func(r *web.Request, userID string, request authorizeRequest) *web.Response

func decide(r *web.Request, outcome decision) *web.Response {
	fields, err := r.Bind[authorizeFields]()
	if err != nil {
		return web.Fail(err)
	}
	parsed := parseAuthorizeParams(fields.values())
	if refused := parseRefusal(parsed); refused != nil {
		return refused
	}
	current := session.Current(r)
	if current == nil {
		return forms.Refusal(r, http.StatusUnauthorized, "Sign in again to finish this.")
	}
	if sessionRefusal(current) != "" {
		return forms.Refusal(r, http.StatusForbidden, "This session cannot approve a device.")
	}
	if _, over := overLimit(r.Context(), consentRateKey+current.UserID, consentLimit); over {
		return forms.Refusal(r, http.StatusTooManyRequests, "Too many attempts. Wait a moment and try again.")
	}
	return outcome(r, current.UserID, parsed.request)
}

func approve(r *web.Request, userID string, request authorizeRequest) *web.Response {
	code, err := services.From(r.Context()).DeviceCodeCreate(r.Context(), usersrpc.DeviceCreateCodeRequest{
		UserID: userID, CodeChallenge: request.CodeChallenge, RedirectURI: request.RedirectURI,
		DeviceName: request.DeviceName, Platform: request.Platform,
	})
	if err != nil {
		return forms.Refusal(r, http.StatusBadGateway, "Could not reach the account service. Try again in a moment.")
	}
	target := callbackURL(redirectURI(request.RedirectURI), "code", code, "state", request.State)
	return forms.Ok(r, map[string]any{"ok": true, "action": "approved", "target": target})
}

func cancel(r *web.Request, _ string, request authorizeRequest) *web.Response {
	target := callbackURL(redirectURI(request.RedirectURI), "error", "access_denied", "state", request.State)
	return forms.Ok(r, map[string]any{"ok": true, "action": "cancelled", "target": target})
}

func authorizeAction(r *web.Request) *web.Response {
	switch forms.ActionName(r) {
	case "approve":
		return decide(r, approve)
	case "cancel":
		return decide(r, cancel)
	}
	return web.Abort(http.StatusNotFound)
}
