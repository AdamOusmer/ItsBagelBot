// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/httpclient"
)

const spotifyTokenURL = "https://accounts.spotify.com/api/token"

func CheckSpotifyApp(ctx context.Context, clientID, clientSecret string) (bool, error) {
	form := url.Values{"grant_type": {"client_credentials"}}
	res, err := httpclient.Form(form).
		BasicAuth(clientID, clientSecret).
		Timeout(5*time.Second).
		CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }).
		Post(ctx, spotifyTokenURL)
	if err != nil {
		return false, err
	}
	switch res.Status {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		return false, nil
	case http.StatusOK:
		body, err := res.JSON[struct {
			AccessToken string `json:"access_token"`
		}]()
		if err == nil && body.AccessToken != "" {
			return true, nil
		}
	}
	return false, ErrProtocol
}
