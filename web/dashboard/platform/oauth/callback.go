// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import (
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/cookie"

	"ItsBagelBot/web/dashboard/platform/cookies"
)

func StateCookie(name, token, userID string) *http.Cookie {
	return cookie.New(name, token+":"+userID, cookies.StateTTL)
}

func MatchState(returned, stored string) (string, bool) {
	token, userID, _ := strings.Cut(stored, ":")
	return userID, stateMatches(returned, token)
}

func CallbackCode(query url.Values, storedState string) string {
	if !stateMatches(query.Get("state"), storedState) {
		return ""
	}
	return query.Get("code")
}

func stateMatches(state, stored string) bool {
	return state != "" && state == stored
}
