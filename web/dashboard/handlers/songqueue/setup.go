// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package songqueue

import (
	"sync"

	"go.laravel.com/web"

	"ItsBagelBot/web/dashboard/platform/oauth"
	"ItsBagelBot/web/dashboard/services"
)

func SetupProps(r *web.Request, svc *services.Services, userID string) map[string]any {
	ctx := r.Context()
	var connected, needsReconnect bool
	var present bool
	var clientID string
	var wg sync.WaitGroup
	wg.Go(func() {
		if status, err := svc.SpotifyStatus(ctx, userID); err == nil {
			connected, needsReconnect = status.Present, status.NeedsReconnect
		}
	})
	wg.Go(func() {
		if app, err := svc.SpotifyAppStatus(ctx, userID); err == nil {
			present, clientID = app.Present, app.ClientID
		}
	})
	wg.Wait()
	redirectURI := svc.Config.SpotifyRedirectURI
	slug, warning := oauth.SpotifyFeedback(r.URL.Query(), redirectURI)
	return map[string]any{
		"needsReconnect": needsReconnect,
		"connected":      connected,
		"app":            map[string]any{"present": present, "clientId": clientID},
		"redirectUri":    redirectURI,
		"errorSlug":      slug,
		"connectWarning": warning,
	}
}
