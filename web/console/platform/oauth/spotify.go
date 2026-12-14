// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import (
	"net/url"
	"slices"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

var spotifyErrors = []string{"state", "oauth", "notoken", "noapp", "unconfigured", "store", "declined", gossiprpc.SpotifyCodeInvalidClient}

func SpotifyFeedback(query url.Values, redirectURI string) (failure, warning string) {
	if slug := query.Get("e"); slices.Contains(spotifyErrors, slug) {
		failure = slug
	} else if redirectURI == "" {
		failure = "unconfigured"
	}
	switch slug := query.Get("w"); slug {
	case "owner_premium", "not_registered":
		warning = slug
	}
	return failure, warning
}
