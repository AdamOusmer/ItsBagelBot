// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import (
	"ItsBagelBot/pkg/catalog"
	"ItsBagelBot/pkg/importer"
)

type accessRow struct {
	level      float64
	perm       catalog.Perm
	label      string
	recognized bool
}

var accessLevels = []accessRow{
	{100, catalog.PermEveryone, "Everyone", true},
	{250, catalog.PermSub, "Subscriber", true},
	{300, catalog.PermEveryone, "Regular", false},
	{400, catalog.PermVIP, "VIP", true},
	{500, catalog.PermMod, "Moderator", true},
	{1000, catalog.PermLeadMod, "Super Moderator", true},
	{1500, catalog.PermBroadcaster, "Broadcaster", true},
}

func accessRowFor(level float64) (accessRow, bool) {
	for _, row := range accessLevels {
		if row.level == level {
			return row, true
		}
	}
	return accessRow{}, false
}

func mapAccessLevel(level float64) (catalog.Perm, bool) {
	row, found := accessRowFor(level)
	if !found {
		return catalog.PermEveryone, false
	}
	return row.perm, row.recognized
}

func levelLabel(level float64) string {
	if row, found := accessRowFor(level); found {
		return row.label
	}
	return "unknown level " + importer.JSNumber(level)
}
