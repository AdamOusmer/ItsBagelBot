// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package oauth

import "net/url"

func CallbackCode(query url.Values, storedState string) string {
	if !stateMatches(query.Get("state"), storedState) {
		return ""
	}
	return query.Get("code")
}

func stateMatches(state, stored string) bool {
	return state != "" && state == stored
}
