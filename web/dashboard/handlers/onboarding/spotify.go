// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package onboarding

import (
	"slices"
	"sync"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/services"
)

var (
	spotifyErrorSlugs = []string{"state", "oauth", "notoken", "noapp", "unconfigured", "store", "declined"}
	spotifyWarnings   = []string{"owner_premium", "not_registered"}
)

func allowed(values []string, raw string) string {
	if slices.Contains(values, raw) {
		return raw
	}
	return ""
}

func spotifySetup(r *web.Request, svc *services.Services, userID string) map[string]any {
	ctx := r.Context()
	var connected bool
	var present bool
	var clientID string
	var wg sync.WaitGroup
	wg.Go(func() {
		if status, err := svc.SpotifyStatus(ctx, userID); err == nil {
			connected = status.Present
		}
	})
	wg.Go(func() {
		if app, err := svc.SpotifyAppStatus(ctx, userID); err == nil {
			present, clientID = app.Present, app.ClientID
		}
	})
	wg.Wait()
	query := r.URL.Query()
	redirectURI := svc.Config.SpotifyRedirectURI
	slug := allowed(spotifyErrorSlugs, query.Get("e"))
	if slug == "" && redirectURI == "" {
		slug = "unconfigured"
	}
	return map[string]any{
		"connected":      connected,
		"app":            map[string]any{"present": present, "clientId": clientID},
		"redirectUri":    redirectURI,
		"errorSlug":      slug,
		"connectWarning": allowed(spotifyWarnings, query.Get("w")),
	}
}
