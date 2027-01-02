// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var timersModule = ModuleDef{
	ID:               ModTimers,
	Label:            "Timers",
	Tagline:          "Post repeating chat messages on a schedule while you are live.",
	Description:      "Set messages the bot repeats on a schedule while you are live: announcements, socials, reminders. Each timer keeps its own interval and only fires during the stream. Add, edit and arm them on this page.",
	Category:         "Chat",
	DefaultEnabled:   false,
	Href:             "/timers",
	DelegateSections: []string{"modules", "commands", "timers"},
	Replies:          []Reply{},
}
