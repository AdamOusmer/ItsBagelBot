// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package importer

import "ItsBagelBot/pkg/catalog"

var PermTiers = []catalog.Perm{
	catalog.PermEveryone,
	catalog.PermSub,
	catalog.PermVIP,
	catalog.PermMod,
	catalog.PermLeadMod,
	catalog.PermBroadcaster,
}

var permissionAliases = map[string]catalog.Perm{
	"everyone":    catalog.PermEveryone,
	"viewer":      catalog.PermEveryone,
	"viewers":     catalog.PermEveryone,
	"user":        catalog.PermEveryone,
	"regular":     catalog.PermEveryone,
	"regulars":    catalog.PermEveryone,
	"follower":    catalog.PermEveryone,
	"followers":   catalog.PermEveryone,
	"subscriber":  catalog.PermSub,
	"subscribers": catalog.PermSub,
	"sub":         catalog.PermSub,
	"subs":        catalog.PermSub,
	"vip":         catalog.PermVIP,
	"vips":        catalog.PermVIP,
	"twitch_vip":  catalog.PermVIP,
	"moderator":   catalog.PermMod,
	"moderators":  catalog.PermMod,
	"mod":         catalog.PermMod,
	"mods":        catalog.PermMod,
	"lead_mod":    catalog.PermLeadMod,
	"broadcaster": catalog.PermBroadcaster,
	"streamer":    catalog.PermBroadcaster,
	"owner":       catalog.PermBroadcaster,
}

func MapPermission(raw string) (catalog.Perm, bool) {
	label := LowerJS(TrimJS(raw))
	if label == "" {
		return catalog.PermEveryone, true
	}
	if mapped, ok := permissionAliases[label]; ok {
		return mapped, true
	}
	return catalog.PermEveryone, false
}
