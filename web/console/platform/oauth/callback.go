// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import (
	"net/http"
	"strings"

	"go.laravel.com/cookie"

	"ItsBagelBot/web/console/platform/cookies"
)

func StateCookie(name, token, userID string) *http.Cookie {
	return cookie.New(name, token+":"+userID, cookies.StateTTL)
}

func MatchState(returned, stored string) (string, bool) {
	token, userID, _ := strings.Cut(stored, ":")
	return userID, stateMatches(returned, token)
}

func stateMatches(state, stored string) bool {
	return state != "" && state == stored
}
