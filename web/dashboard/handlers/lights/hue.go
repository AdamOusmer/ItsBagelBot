// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lights

import (
	"net/url"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"go.uber.org/zap"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	huerpc "ItsBagelBot/internal/domain/rpc/hue"
	"ItsBagelBot/pkg/catalog"

	"ItsBagelBot/web/console/platform/oauth"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/handlers/commands"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

const (
	hueLoginPath   = "/login?next=/hue"
	hueStateCookie = "hue_oauth_state"
	hueStateBytes  = 32
	hueAuthorize   = "https://api.meethue.com/v2/oauth2/authorize?"
)

type hueProblem string

const (
	hueState        hueProblem = "state"
	hueDeclined     hueProblem = "declined"
	hueSignIn       hueProblem = gossiprpc.HueCodeSignIn
	hueBridge       hueProblem = gossiprpc.HueCodeBridge
	hueStore        hueProblem = "store"
	hueUnconfigured hueProblem = "unconfigured"
)

var hueProblems = []hueProblem{hueState, hueDeclined, hueSignIn, hueBridge, hueStore, hueUnconfigured}

var hueConnectionActions = map[string]web.Handler{
	"disconnect": commands.ModuleAction(catalog.ModHue, "disconnect", disconnectHue, commands.ModuleActionOpts{Invalid: "Invalid request."}),
}

func disconnectHue(c call) (outcome, error) {
	return outcome{}, services.From(c.Request.Context()).HueDisconnect(c.Request.Context(), c.UserID)
}

func hueProps(r *web.Request) inertia.Props {
	query := r.URL.Query()
	problem := hueProblem(query.Get("e"))
	if !slices.Contains(hueProblems, problem) {
		problem = ""
	}
	handoff := ""
	if !session.HasOwnerAccess(session.Current(r)) {
		handoff = middleware.RequestOrigin(r) + huePath
	}
	return inertia.Props{"justConnected": query.Get("connected") == "1", "problem": problem, "handoffUrl": handoff}
}

func hueFailure(problem hueProblem) *web.Response {
	return web.Redirect(huePath + "?e=" + string(problem))
}

func hueActor(r *web.Request) (current *session.Session, refused *web.Response) {
	current = session.Current(r)
	if current == nil {
		return nil, web.Redirect(hueLoginPath)
	}
	if !session.HasOwnerAccess(current) {
		return nil, web.Redirect("/")
	}
	return current, nil
}

func Connect(r *web.Request) *web.Response {
	current, refused := hueActor(r)
	if refused != nil {
		return refused
	}
	clientID := services.From(r.Context()).Config.HueClientID
	if clientID == "" {
		return hueFailure(hueUnconfigured)
	}
	state := oauth.RandomToken(hueStateBytes)
	query := url.Values{"response_type": {"code"}, "client_id": {clientID}, "state": {state}}
	return web.Redirect(hueAuthorize + query.Encode()).
		WithCookie(oauth.StateCookie(hueStateCookie, state, current.EffectiveID()))
}

func Callback(r *web.Request) *web.Response {
	current, refused := hueActor(r)
	if refused != nil {
		return refused
	}
	userID, matched := oauth.MatchState(r.URL.Query().Get("state"), r.CookieValue(hueStateCookie))
	if !matched || userID != current.EffectiveID() {
		return hueFailure(hueState)
	}
	return finishHue(r, current).WithoutCookie(hueStateCookie)
}

func finishHue(r *web.Request, current *session.Session) *web.Response {
	switch r.URL.Query().Get("error") {
	case "":
	case "access_denied":
		return hueFailure(hueDeclined)
	default:
		return hueFailure(hueSignIn)
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		return hueFailure(hueState)
	}
	if problem := connectHue(r, current.EffectiveID(), code); problem != "" {
		return hueFailure(problem)
	}
	services.From(r.Context()).AuditImpersonation(r.Context(), current, "hue:connect", "")
	return web.Redirect(huePath + "?connected=1")
}

func connectHue(r *web.Request, userID, code string) hueProblem {
	ctx := r.Context()
	svc := services.From(ctx)
	grant, err := svc.HueExchange(ctx, userID, code)
	switch {
	case err != nil:
		svc.Log.Warn("hue code exchange failed", zap.Error(err))
		return hueSignIn
	case grant.Error == gossiprpc.HueCodeBridge:
		return hueBridge
	case grant.Error != "":
		return hueSignIn
	}
	if err := svc.HueConnect(ctx, huerpc.ConnectionSetRequest{UserID: userID, RefreshToken: grant.RefreshToken, AppKey: grant.AppKey}); err != nil {
		svc.Log.Error("hue connection store failed", zap.Error(err))
		return hueStore
	}
	return ""
}
