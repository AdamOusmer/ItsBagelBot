// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var emoteplayModule = ModuleDef{
	ID:             ModEmoteplay,
	Label:          "Emote Pyramids & Streaks",
	Tagline:        "Celebrate chat-built emote pyramids and emote streaks.",
	Description:    "Watch chat build emote pyramids (the same emote stacked 1, 2, 3 and back down to 1) and emote streaks (a run of single-emote messages), and let the bot cheer when they land. Fully automatic: no commands, no setup. A pyramid only counts when it is built cleanly, line by line, with nothing else posted in between.",
	Category:       "Chat",
	DefaultEnabled: false,
	Replies:        []Reply{},
}
