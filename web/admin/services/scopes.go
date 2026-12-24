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

const (
	familyUsers     fabric.Family = "users"
	familyUser      fabric.Family = "user"
	familyUserLogin fabric.Family = "user-login"
	familyToken     fabric.Family = "token"
	familyAuth      fabric.Family = "auth"
	familyStaff     fabric.Family = "staff"
	familyAudit     fabric.Family = "audit"
)

func userKeys(id string, _ []string) []string {
	return []string{familyUsers.Key(""), familyUser.Key(id), familyToken.Key(id), familyAuth.Key(id)}
}

func renamedUserKeys(id string, logins []string) []string {
	keys := userKeys(id, nil)
	for _, login := range logins {
		keys = append(keys, familyUserLogin.Key(strings.ToLower(login)))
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
		invalidate.ScopeStaff:          fixed(familyStaff.Key(""), familyAuth.Key("")),
		invalidate.ScopeAudit:          fixed(familyAudit.Key("")),
		invalidate.ScopeNotifications:  fixed(fabric.FamilyNotifications.Key("")),
		invalidate.ScopeUser:           userKeys,
		"*":                            userKeys,
	}
	for _, name := range []invalidate.Scope{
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
