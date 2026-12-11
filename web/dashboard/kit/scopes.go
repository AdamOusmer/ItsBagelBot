// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"slices"

	"ItsBagelBot/internal/domain/twitchauth"
)

func TwitchScopes(override []string) []string {
	if len(override) > 0 {
		return override
	}
	return append([]string{"openid"}, twitchauth.Required()...)
}

func TwitchScopeGap(override, granted []string) bool {
	if granted == nil {
		return false
	}
	wanted := slices.DeleteFunc(slices.Clone(TwitchScopes(override)), func(scope string) bool { return scope == "openid" })
	return len(ScopeGap(wanted, granted)) > 0
}
