// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package module

import (
	"ItsBagelBot/internal/domain/event/lane"
	"ItsBagelBot/internal/domain/perm"
)

type Role int

const (
	RoleEveryone Role = iota
	RoleSubscriber
	RoleVIP
	RoleModerator
	RoleLeadModerator
	RoleBroadcaster
)

var badgeRoles = map[string]Role{
	"broadcaster":    RoleBroadcaster,
	"lead_moderator": RoleLeadModerator,
	"moderator":      RoleModerator,
	"vip":            RoleVIP,
	"subscriber":     RoleSubscriber,
	"founder":        RoleSubscriber,
}

var permAliases = map[string]perm.Level{
	"subscriber": perm.Sub,
	"moderator":  perm.Mod,
}

func ParseRole(env lane.Envelope) Role {
	role := RoleEveryone
	if env.ChatterUserID != "" && env.ChatterUserID == env.BroadcasterUserID {
		role = RoleBroadcaster
	}
	for _, b := range env.Badges {
		if r, ok := badgeRoles[b.SetID]; ok && r > role {
			role = r
		}
	}
	return role
}

// ParsePerm reports an unknown value as broadcaster only; a caller reading a held role, not a required one, must use Everyone instead.
func ParsePerm(raw string) (Role, bool) {
	if raw == "" {
		return RoleEveryone, true
	}
	level, ok := permAliases[raw]
	if !ok {
		level, ok = perm.Parse(raw)
	}
	if !ok {
		return RoleBroadcaster, false
	}
	return Role(level.Rank()), true
}

func (r Role) Allows(required Role) bool { return r >= required }
