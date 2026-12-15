// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"errors"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/cookie"
	"go.laravel.com/web"
	"go.uber.org/zap"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
	overlaysrpc "ItsBagelBot/internal/domain/rpc/overlays"
	spotifyrpc "ItsBagelBot/internal/domain/rpc/spotify"

	"ItsBagelBot/web/console/platform/cookies"
	"ItsBagelBot/web/console/platform/oauth"
	"ItsBagelBot/web/console/platform/session"
	"ItsBagelBot/web/dashboard/services"
)

const (
	loginPath           = "/login?next=/songqueue"
	spotifyStateCookie  = "spotify_oauth_state"
	spotifyReturnCookie = "spotify_oauth_return"
	spotifyStateBytes   = 32
	spotifyAuthorize    = "https://accounts.spotify.com/authorize?"
	songqueuePath       = "/songqueue"
	welcomePath         = "/welcome"
)

type connectSlug string

type connectFailure struct{ slug connectSlug }

func (f connectFailure) Error() string { return string(f.slug) }

type connectDestination string

const SpotifyLibraryPath = "/overlays/browse/spotify"
const stylePrefix = SpotifyLibraryPath + "?style="

func feedbackURL(back connectDestination, query string) string {
	if strings.Contains(string(back), "?") {
		return string(back) + "&" + query
	}
	return string(back) + "?" + query
}

func failTo(slug connectSlug, back connectDestination) *web.Response {
	return web.Redirect(feedbackURL(back, "e="+string(slug)))
}

func returnPath(raw string) connectDestination {
	if raw == welcomePath || raw == SpotifyLibraryPath {
		return connectDestination(raw)
	}
	if style, ok := strings.CutPrefix(raw, stylePrefix); ok {
		if slices.Contains(overlaysrpc.SongStyles, overlaysrpc.SongStyle(style)) {
			return connectDestination(raw)
		}
		return SpotifyLibraryPath
	}
	return songqueuePath
}

func connectReturn(q url.Values) connectDestination {
	switch q.Get("return") {
	case "welcome":
		return welcomePath
	case "overlay":
		return returnPath(stylePrefix + q.Get("style"))
	default:
		return songqueuePath
	}
}

func actor(r *web.Request) (current *session.Session, refused *web.Response) {
	current = session.Current(r)
	if current == nil {
		return nil, web.Redirect(loginPath)
	}
	if !session.HasOwnerAccess(current) {
		return nil, web.Redirect("/")
	}
	return current, nil
}

func authorizeURL(cfg services.Config, clientID, state string) string {
	pairs := [][2]string{
		{"response_type", "code"},
		{"client_id", clientID},
		{"redirect_uri", cfg.SpotifyRedirectURI},
		{"state", state},
		{"scope", strings.Join(cfg.SpotifyScopes, " ")},
		{"show_dialog", "true"},
	}
	parts := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		parts = append(parts, pair[0]+"="+url.QueryEscape(pair[1]))
	}
	return spotifyAuthorize + strings.Join(parts, "&")
}

func Connect(r *web.Request) *web.Response {
	current, refused := actor(r)
	if refused != nil {
		return refused
	}
	svc := services.From(r.Context())
	back := connectReturn(r.URL.Query())
	if svc.Config.SpotifyRedirectURI == "" {
		return failTo("unconfigured", back)
	}
	app := NewStore(svc, current.EffectiveID()).App(r.Context())
	if !app.Present {
		return failTo("noapp", back)
	}
	state := oauth.RandomToken(spotifyStateBytes)
	return web.Redirect(authorizeURL(svc.Config, app.ClientID, state)).
		WithCookie(oauth.StateCookie(spotifyStateCookie, state, current.EffectiveID())).
		WithCookie(cookie.New(spotifyReturnCookie, string(back), cookies.StateTTL))
}

func tokenPresent(r *web.Request, svc *services.Services, userID string) (bool, error) {
	status, err := svc.SpotifyStatus(r.Context(), userID)
	if err != nil {
		return false, connectFailure{"store"}
	}
	return status.Present, nil
}

type spotifyGrant struct {
	refreshToken string
	scopes       []string
	warning      string
}

func exchangeCode(r *web.Request, svc *services.Services, userID, code string) (spotifyGrant, error) {
	reply, err := svc.SpotifyExchange(r.Context(), gossiprpc.Request{ChannelID: userID, Code: code})
	if err == nil && reply.Error == "" {
		return spotifyGrant{refreshToken: reply.RefreshToken, scopes: reply.Scopes, warning: reply.Warning}, nil
	}
	if err == nil && reply.Error == gossiprpc.SpotifyCodeInvalidClient {
		svc.Log.Warn("spotify code exchange rejected invalid client")
		return spotifyGrant{}, connectFailure{gossiprpc.SpotifyCodeInvalidClient}
	}
	svc.Log.Warn("spotify code exchange failed", zap.Error(err))
	return spotifyGrant{}, connectFailure{"oauth"}
}

func requireStoredToken(r *web.Request, svc *services.Services, userID string) error {
	present, err := tokenPresent(r, svc, userID)
	if err == nil && !present {
		err = connectFailure{"notoken"}
	}
	return err
}

func storeGrant(r *web.Request, svc *services.Services, userID string, grant spotifyGrant) error {
	if grant.refreshToken == "" {
		return requireStoredToken(r, svc, userID)
	}
	request := spotifyrpc.RefreshTokenSetRequest{UserID: userID, RefreshToken: grant.refreshToken, Scopes: grant.scopes}
	if err := svc.SpotifySetToken(r.Context(), request); err != nil {
		svc.Log.Error("spotify token store failed", zap.Error(err))
		return connectFailure{"store"}
	}
	return nil
}

func finishConnect(r *web.Request, svc *services.Services, current *session.Session, back connectDestination) (string, error) {
	userID := current.EffectiveID()
	alreadyConnected, err := tokenPresent(r, svc, userID)
	if err != nil {
		return "", err
	}
	grant, err := exchangeCode(r, svc, userID, r.URL.Query().Get("code"))
	if err != nil {
		return "", err
	}
	if err := storeGrant(r, svc, userID, grant); err != nil {
		return "", err
	}
	if !alreadyConnected {
		_, err = NewStore(svc, userID).configureOnConnect(r.Context(), !strings.HasPrefix(string(back), SpotifyLibraryPath))
	}
	if err != nil {
		return "", err
	}
	svc.AuditImpersonation(r.Context(), current, "spotify:connect", "")
	return grant.warning, nil
}

func connectedPath(back connectDestination, warning string) string {
	if warning == "" {
		return feedbackURL(back, "connected=1")
	}
	return feedbackURL(back, "connected=1&w=") + url.QueryEscape(warning)
}

func failedConnect(svc *services.Services, err error, back connectDestination) *web.Response {
	var failure connectFailure
	if errors.As(err, &failure) {
		return failTo(failure.slug, back)
	}
	svc.Log.Error("spotify callback failed", zap.Error(err))
	return web.Fail(err)
}

func Callback(r *web.Request) *web.Response {
	current, refused := actor(r)
	if refused != nil {
		return refused
	}
	userID, ok := oauth.MatchState(r.URL.Query().Get("state"), r.CookieValue(spotifyStateCookie))
	if !ok || userID != current.EffectiveID() {
		return failTo("state", songqueuePath)
	}
	back := returnPath(r.CookieValue(spotifyReturnCookie))
	return callbackResult(r, current, back).WithoutCookie(spotifyStateCookie).WithoutCookie(spotifyReturnCookie)
}

func callbackResult(r *web.Request, current *session.Session, back connectDestination) *web.Response {
	switch r.URL.Query().Get("error") {
	case "":
	case "access_denied":
		return failTo("declined", back)
	case gossiprpc.SpotifyCodeInvalidClient:
		return failTo(gossiprpc.SpotifyCodeInvalidClient, back)
	default:
		return failTo("oauth", back)
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		return failTo("state", back)
	}
	svc := services.From(r.Context())
	warning, err := finishConnect(r, svc, current, back)
	if err != nil {
		return failedConnect(svc, err, back)
	}
	return web.Redirect(connectedPath(back, warning))
}
