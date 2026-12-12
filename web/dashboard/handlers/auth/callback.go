// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package auth

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/cookie"
	"go.laravel.com/web"
	"go.uber.org/zap"

	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/platform/cookies"
	"ItsBagelBot/web/dashboard/platform/oauth"
	"ItsBagelBot/web/dashboard/platform/rpc"
	"ItsBagelBot/web/dashboard/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

type loginFailure string

const (
	failDeclined loginFailure = "declined"
	failOAuth    loginFailure = "oauth"
	failState    loginFailure = "state"
	failBot      loginFailure = "bot"
	failScope    loginFailure = "scope"
	failLink     loginFailure = "link"
	failRetry    loginFailure = "retry"
	failBanned   loginFailure = "banned"
)

type identity struct{ userID, login, displayName string }

type signIn struct {
	tokens oauth.Tokens
	id     identity
	email  string
	prior  prior
	reauth bool
}

type loginAttempt struct {
	code, nonce, next, reauthID string
}

func (a loginAttempt) reject(svc *services.Services, step loginFailure) *web.Response {
	svc.Count("auth.login", string(step))
	query := url.Values{"e": {string(step)}}
	if a.reauthID != "" {
		query.Set("reauth", "1")
	}
	if a.next != "" {
		query.Set("next", a.next)
	}
	return web.Redirect("/login?" + query.Encode())
}

func isBot(svc *services.Services, tokens oauth.Tokens) bool {
	return svc.Config.TwitchBotUserID != "" && tokens.Claims.Sub == svc.Config.TwitchBotUserID
}

func lacksOpenID(tokens oauth.Tokens) bool {
	return len(tokens.Scopes) > 0 && !slices.Contains(tokens.Scopes, "openid")
}

func claimRejection(svc *services.Services, tokens oauth.Tokens, reauthID string) loginFailure {
	switch {
	case reauthID != "" && tokens.Claims.Sub != reauthID:
		return failState
	case isBot(svc, tokens):
		return failBot
	case lacksOpenID(tokens):
		return failScope
	}
	return ""
}

func matchesAccount(r *web.Request, userID string) bool {
	if userID == "" {
		return true
	}
	current := session.Current(r)
	return session.IsSelfSignIn(current) && current.UserID == userID
}

func readAttempt(r *web.Request) (loginAttempt, loginFailure) {
	query := r.URL.Query()
	state, _ := splitState(query.Get("state"))
	userID, ok := oauth.MatchState(state, r.CookieValue(cookies.OAuthState))
	if !ok || !matchesAccount(r, userID) {
		return loginAttempt{}, failState
	}
	attempt := loginAttempt{
		code: query.Get("code"), nonce: r.CookieValue(cookies.OAuthNonce),
		next: safeNextPath(r.CookieValue(cookies.LoginNext)), reauthID: userID,
	}
	switch problem := query.Get("error"); {
	case attempt.nonce == "":
		return attempt, failState
	case problem == "access_denied":
		return attempt, failDeclined
	case problem != "":
		return attempt, failOAuth
	case attempt.code == "":
		return attempt, failState
	}
	return attempt, ""
}

func streamerSession(id identity) session.Session {
	return session.New(session.Session{
		UserID: id.userID, Login: id.login, DisplayName: id.displayName,
		SID: oauth.RandomToken(sidBytes), Role: session.RoleStreamer,
	}, session.TTL)
}

func delegationLanding(err error) (string, loginFailure) {
	var refusal *rpc.Error
	if !errors.As(err, &refusal) {
		return "", failRetry
	}
	switch refusal.Message {
	case "cannot delegate to yourself":
		return "/settings?e=self", ""
	case "link already used", "ent: delegation not found":
		return "", failLink
	}
	return "", failRetry
}

func acceptPending(r *web.Request, svc *services.Services, id identity) (landing string, delegated bool, failure loginFailure) {
	pending := r.CookieValue(cookies.PendingDelegation)
	if pending == "" {
		return "", false, ""
	}
	reply, err := svc.DelegationConsume(r.Context(), pending, id.userID, id.login)
	if err != nil {
		landing, failure = delegationLanding(err)
		return landing, false, failure
	}
	if !reply.OK {
		return "", false, failLink
	}
	started := streamerSession(id)
	started.DelegateOf, started.DelegateLogin, started.Sections = reply.OwnerUserID, reply.OwnerLogin, reply.Sections
	session.Start(r, started)
	return "/", true, ""
}

type prior struct {
	login          string
	known, unknown bool
}

func priorLogin(ctx context.Context, svc *services.Services, userID string) prior {
	state, err := svc.AccountState(ctx, userID)
	switch {
	case err == nil:
		return prior{login: strings.ToLower(state.Username), known: true}
	case rpc.CodeOf(err) == rpc.CodeNotFound:
		return prior{}
	}
	return prior{unknown: true}
}

func seedCookies(r *web.Request, svc *services.Services, userID string) []*http.Cookie {
	var seeded []*http.Cookie
	ctx := r.Context()
	if saved, err := svc.UserLocale(ctx, userID); err == nil {
		device := r.CookieValue(kit.LocaleCookie)
		switch {
		case kit.IsLocale(device) && device != saved:
			if err := svc.SetLocale(ctx, userID, device); err != nil {
				svc.Log.Error("callback: sync pre-login locale failed", zap.Error(err))
			}
		case kit.IsLocale(saved):
			seeded = append(seeded, cookie.New(kit.LocaleCookie, saved, cookies.Year))
		}
	}
	if on, err := svc.UserCursor(ctx, userID); err == nil {
		value := "0"
		if on {
			value = "1"
		}
		seeded = append(seeded, cookie.New(session.CursorCookie, value, cookies.Year))
	}
	return seeded
}

type loginResult struct {
	cookies []*http.Cookie
	landing string
	signup  bool
	err     error
}

type signInReads struct {
	banned  bool
	account *oauth.Account
	prior   prior
}

func readSignIn(ctx context.Context, svc *services.Services, tokens oauth.Tokens) signInReads {
	var reads signInReads
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); reads.banned = svc.IsBanned(ctx, tokens.Claims.Sub) }()
	go func() { defer wg.Done(); reads.account = client(svc).ReadAccount(ctx, tokens) }()
	go func() { defer wg.Done(); reads.prior = priorLogin(ctx, svc, tokens.Claims.Sub) }()
	wg.Wait()
	return reads
}

func verifiedSignIn(r *web.Request, svc *services.Services, attempt loginAttempt) (signIn, loginFailure, error) {
	tokens, err := client(svc).Exchange(r.Context(), attempt.code, attempt.nonce)
	if errors.Is(err, oauth.ErrClaims) {
		return signIn{}, failState, nil
	}
	if errors.Is(err, oauth.ErrProtocol) {
		return signIn{}, failOAuth, nil
	}
	if err != nil {
		return signIn{}, "", err
	}
	if rejected := claimRejection(svc, tokens, attempt.reauthID); rejected != "" {
		return signIn{}, rejected, nil
	}
	reads := readSignIn(r.Context(), svc, tokens)
	if reads.banned {
		return signIn{}, failBanned, nil
	}
	if reads.account == nil {
		return signIn{}, failRetry, nil
	}
	id := identity{userID: tokens.Claims.Sub, login: reads.account.Login, displayName: reads.account.DisplayName}
	return signIn{tokens: tokens, id: id, email: reads.account.Email, prior: reads.prior, reauth: attempt.reauthID != ""}, "", nil
}

func registerAccount(r *web.Request, svc *services.Services, in signIn) (signup bool, failure loginFailure) {
	ctx, id := r.Context(), in.id
	prior, existing, priorUnknown := in.prior.login, in.prior.known, in.prior.unknown
	profile := services.UserProfile{UserID: id.userID, Username: id.login, DisplayName: id.displayName, Email: in.email}
	if err := svc.UpsertUser(ctx, profile); err != nil {
		svc.Log.Error("callback: upsert_user failed, refusing session", zap.Error(err))
		return false, failRetry
	}
	signup = !existing && !priorUnknown
	switch {
	case signup:
		_, via := splitState(r.URL.Query().Get("state"))
		svc.Count("signup.via", via, "signup")
		svc.EdgePurger.SchedulePurgeChannel(ctx, id.userID, id.login)
	case existing && prior != id.login:
		svc.Fabric.EvictRenamed(id.userID, []string{id.login, prior})
	}
	return signup, in.saveGrant(r, svc)
}

func (in signIn) saveGrant(r *web.Request, svc *services.Services) loginFailure {
	grant := services.Grant{AccessToken: in.tokens.AccessToken, RefreshToken: in.tokens.RefreshToken}
	if len(in.tokens.Scopes) > 0 {
		grant.Scopes = in.tokens.Scopes
	}
	if err := svc.SaveGrant(r.Context(), in.id.userID, grant); err != nil {
		svc.Log.Error("callback: grant_save failed", zap.Error(err))
		if in.reauth {
			return failRetry
		}
	}
	return ""
}

func completeLogin(r *web.Request, svc *services.Services, attempt loginAttempt) (loginResult, loginFailure) {
	in, failure, err := verifiedSignIn(r, svc, attempt)
	if failure != "" || err != nil {
		return loginResult{err: err}, failure
	}
	signup, failure := registerAccount(r, svc, in)
	if failure != "" {
		return loginResult{}, failure
	}
	forget := cookie.Forget(cookies.PendingDelegation)
	seeded := seedCookies(r, svc, in.id.userID)
	landing, delegated, failure := acceptPending(r, svc, in.id)
	if failure != "" {
		return loginResult{cookies: append(seeded, forget)}, failure
	}
	if !delegated {
		started := streamerSession(in.id)
		started.Scopes = in.tokens.Scopes
		session.Start(r, started)
	}
	return loginResult{cookies: append(seeded, forget), landing: landing, signup: signup}, ""
}

func (done loginResult) destination(r *web.Request, next string) string {
	if done.landing != "" {
		return done.landing
	}
	if !done.signup {
		return cmp.Or(next, "/")
	}
	path, _, _ := strings.Cut(strings.SplitN(next, "#", 2)[0], "?")
	switch path {
	case "/welcome", "/welcome/import":
		return next
	case kit.DesktopAuthorizePath:
		r.Session().Put(session.DesktopReturn, next)
	}
	return "/welcome"
}

func finished(res *web.Response, extra []*http.Cookie) *web.Response {
	for _, name := range []string{cookies.OAuthState, cookies.OAuthNonce, cookies.LoginNext} {
		res = res.WithoutCookie(name)
	}
	for _, c := range extra {
		res = res.WithCookie(c)
	}
	return res
}

func Callback(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	attempt, failure := readAttempt(r)
	if failure == failState {
		return attempt.reject(svc, failure)
	}
	var done loginResult
	if failure == "" {
		done, failure = completeLogin(r, svc, attempt)
	}
	if done.err != nil && attempt.reauthID == "" {
		return web.Fail(done.err)
	}
	if done.err != nil {
		svc.Log.Error("callback: reauthorization failed", zap.Error(done.err))
		failure = failRetry
	}
	if failure != "" {
		return finished(attempt.reject(svc, failure), done.cookies)
	}
	svc.Count("auth.login", "ok")
	return finished(web.Redirect(done.destination(r, attempt.next)), done.cookies)
}
