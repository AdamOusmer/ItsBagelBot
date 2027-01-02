// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fabric

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"ItsBagelBot/internal/domain/invalidate"
	"ItsBagelBot/internal/domain/validate"
)

type ScopeFunc func(id string, logins []string) []string

type Scopes map[invalidate.Scope]ScopeFunc

func keysOf(families ...Family) ScopeFunc {
	return func(id string, _ []string) []string {
		var prefixes []string
		for _, family := range families {
			prefixes = append(prefixes, family.Key(id))
		}
		return prefixes
	}
}

func (f *Fabric) Broadcast(ctx context.Context, scope invalidate.Scope, id string) {
	f.Cache.Invalidate(f.route(scope)(id, nil)...)
	if err := f.invalidations().Announce(scope, id); err != nil {
		slog.ErrorContext(ctx, "cache broadcast failed", "scope", scope, "error", err)
	}
}

func (f *Fabric) route(scope invalidate.Scope) ScopeFunc {
	if route, ok := f.scopes[scope]; ok {
		return route
	}
	return f.scopes["*"]
}

func widen(prefix string) string {
	if prefix == "*" || strings.HasSuffix(prefix, ":*") {
		return strings.TrimSuffix(prefix, "*")
	}
	return strings.Replace(prefix, ":*:", "::", 1)
}

var stateKeys = keysOf(FamilyState)

func renamedLogins(keys []string) []string {
	var logins []string
	for _, key := range keys {
		if login := strings.ToLower(key); validate.LoginPattern.MatchString(login) {
			logins = append(logins, login)
		}
	}
	return logins
}

func renamedKeys(id string, logins []string) []string {
	keys := stateKeys(id, nil)
	for _, login := range renamedLogins(logins) {
		keys = append(keys, FamilyLogin.Key(login))
	}
	return keys
}

var userFamilies = []Family{
	FamilyGrant, FamilyState, familyTier, FamilyCommands, FamilyModules,
	FamilyAutomations, FamilyDelegations, FamilyGoveeDevices, FamilyGoveeScenes, FamilyFetches,
}

func userPrefixes(id string) []string {
	return keysOf(userFamilies...)(id, nil)
}

var accountKeys = keysOf(append(slices.Clone(userFamilies), FamilyBan)...)

var none = keysOf()

var (
	delegationKeys = func(id string, logins []string) []string {
		return append(keysOf(FamilyDelegations)(id, logins), FamilyDelegationToken.Key(""))
	}
	notificationKeys = func(id string, logins []string) []string {
		if id == "*" {
			id = ""
		}
		return keysOf(FamilyNotifications)(id, logins)
	}
)

func DashboardScopes() Scopes {
	table := Scopes{
		invalidate.ScopeGrant:         keysOf(FamilyGrant, FamilyState),
		invalidate.ScopeStatus:        keysOf(FamilyState, familyTier, FamilyBan),
		invalidate.ScopeCommands:      keysOf(FamilyCommands),
		invalidate.ScopeModules:       keysOf(FamilyModules, FamilyGoveeDevices, FamilyGoveeScenes),
		invalidate.ScopeAutomations:   keysOf(FamilyAutomations),
		invalidate.ScopeDelegation:    delegationKeys,
		invalidate.ScopeNotifications: notificationKeys,
		invalidate.ScopeLocale:        stateKeys,
		invalidate.ScopeLive:          keysOf(FamilyStreamMeta),
		invalidate.ScopeFetches:       keysOf(FamilyFetches),
		invalidate.ScopeRename:        renamedKeys,
		invalidate.ScopeUser:          accountKeys,
		"*":                           accountKeys,
	}
	for _, name := range []invalidate.Scope{
		invalidate.ScopeTokenWarm, invalidate.ScopeSpotify, invalidate.ScopeOutgress, invalidate.ScopeOutgressPause,
		invalidate.ScopeLoyalty, invalidate.ScopeLoyaltyCounters, invalidate.ScopeUserProjection, invalidate.ScopeOverlays,
	} {
		table[name] = none
	}
	for _, name := range []invalidate.Scope{invalidate.ScopeCommandsPage, invalidate.ScopeLeaderboardPage, invalidate.ScopeSongQueuePage} {
		table[name] = stateKeys
	}
	return table
}
