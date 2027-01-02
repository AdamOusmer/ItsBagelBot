// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import (
	"net/url"
	"slices"

	gossiprpc "ItsBagelBot/internal/domain/rpc/gossip"
)

var spotifyErrors = []string{
	"state", "oauth", "notoken", "noapp", "unconfigured", "store", "declined",
	gossiprpc.SpotifyCodeInvalidClient, gossiprpc.SpotifyCodePremium, gossiprpc.SpotifyCodeOwnerPremium, gossiprpc.SpotifyCodeNotRegistered,
}

func SpotifyFeedback(query url.Values, redirectURI string) string {
	if slug := query.Get("e"); slices.Contains(spotifyErrors, slug) {
		return slug
	}
	if redirectURI == "" {
		return "unconfigured"
	}
	return ""
}
