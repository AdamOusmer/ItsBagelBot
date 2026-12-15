// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"slices"
	"strings"

	"ItsBagelBot/internal/domain/invalidate"

	"ItsBagelBot/web/console/platform/fabric"
)

func (s *Services) WatchUsers() (<-chan struct{}, func()) {
	return s.Fabric.WatchScopes(fabric.WatchSet{invalidate.ScopeStatus, invalidate.ScopeUserProjection, invalidate.ScopeLive,
		invalidate.ScopeUser, invalidate.ScopeGrant, invalidate.ScopeRename})
}

func userKeys(id string, _ []string) []string {
	return []string{"users:", "user:" + id, "token:" + id, "auth:" + id}
}

func renamedUserKeys(id string, logins []string) []string {
	keys := userKeys(id, nil)
	for _, login := range logins {
		keys = append(keys, "user-login:"+strings.ToLower(login))
	}
	return keys
}

func fixed(prefixes ...string) fabric.ScopeFunc {
	return func(string, []string) []string { return slices.Clone(prefixes) }
}

func adminScopes() fabric.Scopes {
	table := fabric.Scopes{
		invalidate.ScopeUserProjection: userKeys,
		invalidate.ScopeStatus:         userKeys,
		invalidate.ScopeGrant:          userKeys,
		invalidate.ScopeRename:         renamedUserKeys,
		invalidate.ScopeStaff:          fixed("staff:", "auth:"),
		invalidate.ScopeAudit:          fixed("audit:"),
		invalidate.ScopeNotifications:  fixed("notifications:"),
		invalidate.ScopeUser:           userKeys,
		"*":                            userKeys,
	}
	for _, name := range []string{
		invalidate.ScopeCommands, invalidate.ScopeModules, invalidate.ScopeDelegation, invalidate.ScopeLocale,
		invalidate.ScopeCommandsPage, invalidate.ScopeLeaderboardPage, invalidate.ScopeSongQueuePage,
		invalidate.ScopeLive, invalidate.ScopeTokenWarm, invalidate.ScopeSpotify, invalidate.ScopeOutgress,
		invalidate.ScopeOutgressPause, invalidate.ScopeAutomations, invalidate.ScopeLoyalty, invalidate.ScopeLoyaltyCounters,
		invalidate.ScopeFetches, invalidate.ScopeOverlays,
	} {
		table[name] = fixed()
	}
	return table
}
