// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package fabric

// A cache read under a family no scope lists stays stale after another pod invalidates it.
type Family string

const (
	FamilyGrant           Family = "grant"
	FamilyState           Family = "state"
	familyTier            Family = "tier"
	FamilyCommands        Family = "commands"
	FamilyModules         Family = "modules"
	FamilyAutomations     Family = "automations"
	FamilyDelegations     Family = "delegations"
	FamilyDelegationToken Family = "delegation-token"
	FamilyGoveeDevices    Family = "govee-devices"
	FamilyGoveeScenes     Family = "govee-scenes"
	FamilyFetches         Family = "fetches"
	FamilyBan             Family = "ban"
	FamilyNotifications   Family = "notifications"
	FamilyLogin           Family = "login"
	FamilyStreamMeta      Family = "stream-meta"
)

func (f Family) Key(id string) string { return string(f) + ":" + id }
