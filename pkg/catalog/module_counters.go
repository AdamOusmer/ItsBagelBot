// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var countersModule = ModuleDef{
	ID:             ModCounters,
	Label:          "Counters",
	Tagline:        "Track wins, deaths, hugs, redeems, anything your chat can count.",
	Description:    "Create channel-wide, per-command, or per-viewer tallies. Adjust them from the dashboard or chat, and bump them from command responses and channel-point rewards.",
	Category:       "Points",
	DefaultEnabled: true,
	NotToggleable:  true,
	Href:           "/counters",
	Replies:        []Reply{},
}
