// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var streamModule = ModuleDef{
	ID:               ModStream,
	Label:            "Stream Management",
	Tagline:          "Set the live title, category and tags, run ads, and drop markers from chat.",
	Description:      "Lead moderators edit the live stream from chat the way Nightbot and StreamElements do: !title / !settitle, !game / !setgame, !tags, !commercial / !ad, and !marker. Each command can be toggled on this page. They ship on. Needs a Twitch re-consent for channel:manage:broadcast and channel:edit:commercial if you signed up before those grants existed.",
	Category:         "Channel",
	DefaultEnabled:   true,
	Section:          true,
	NotToggleable:    true,
	Href:             "/commands",
	DelegateSections: []string{"commands"},
	Replies:          []Reply{},
	Commands: []CommandInfo{
		{Trigger: "!title", Aliases: []string{"!settitle"}, Summary: "Show or set the stream title.", Perm: PermLeadMod},
		{Trigger: "!game", Aliases: []string{"!setgame"}, Summary: "Show or set the stream category.", Perm: PermLeadMod},
		{Trigger: "!tags", Aliases: []string{"!settags"}, Summary: "Show or set stream tags.", Perm: PermLeadMod},
		{Trigger: "!commercial", Aliases: []string{"!ad"}, Summary: "Run a mid-roll commercial (live only).", Perm: PermLeadMod},
		{Trigger: "!marker", Summary: "Drop a stream marker (live only).", Perm: PermLeadMod},
	},
}
