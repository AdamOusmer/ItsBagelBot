// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var automodModule = ModuleDef{
	ID:             "automod",
	Beta:           true,
	Label:          "AutoMod",
	Tagline:        "Catch scams, IP-grabbers and raid spam before your mods do.",
	Description:    "AutoMod keeps an eye on chat for harmful messages and raid floods, so your mods can enjoy the stream too. Depending on how serious a message is, it can warn the sender, remove the message, or hand out a timeout or ban. VIPs, mods and you are always exempt, and anything borderline is left to your human mods. Pick a level from None to All, then adjust each check below. A small safety floor (hate slurs and IP-grabber links) stays on at every level, even with the module off, because that content can put your channel and the bot at risk on Twitch. The rest is up to you.",
	Category:       "Moderation",
	DefaultEnabled: true,
	Replies:        []Reply{},
	Settings: []Field{
		{
			Key:         "level",
			Label:       "Enforcement level",
			Type:        FieldSelect,
			Placeholder: "moderate",
			Options: []FieldOption{
				{Value: "none", Label: "None - safety floor only"},
				{Value: "basic", Label: "Basic - floor + harassment"},
				{Value: "moderate", Label: "Moderate - recommended (default)"},
				{Value: "strict", Label: "All - every check, family-strict"},
			},
			Help: "Sets the default for every check below. The safety floor applies at every level.",
		},
		{
			Key:          "harassment",
			Label:        "Harassment",
			Type:         FieldToggle,
			FollowsLevel: true,
			Help:         "Messages meant to hurt someone: the sender gets a warning and the message is removed. If it keeps happening, a timeout comes next, then a ban.",
		},
		{
			Key:          "sexual",
			Label:        "Sexual content",
			Type:         FieldToggle,
			FollowsLevel: true,
			Help:         "Removes messages with explicit sexual terms.",
		},
		{
			Key:          "profanity",
			Label:        "Profanity",
			Type:         FieldToggle,
			FollowsLevel: true,
			Help:         "Removes plain swearing. Off by default: most channels allow it.",
		},
		{
			Key:          "style",
			Label:        "Caps & symbol spam",
			Type:         FieldToggle,
			FollowsLevel: true,
			Help:         "Removes shouting, symbol walls and character floods. Emote walls (KEKW spam) are recognized and never flagged.",
		},
		{
			Key:          "links",
			Label:        "Link-spam radar",
			Type:         FieldToggle,
			FollowsLevel: true,
			Help:         "Watches for the same link template posted by many different accounts and removes the wave. Single links are never touched.",
		},
		{
			Key:   "clips_only",
			Label: "Twitch clips only",
			Type:  FieldToggle,
			Help:  "Removes messages that contain any link other than a Twitch clip (clips.twitch.tv/… or twitch.tv/…/clip/…). Off by default: turn on when chat should only share clips.",
		},
		{
			Key:         "block_terms",
			Label:       "Blocked terms",
			Type:        FieldTextarea,
			Placeholder: "term one, term two",
			Help:        "Extra words or phrases to flag in your channel. Separate with commas or new lines. Matched even through obfuscation (l33t, look-alike letters).",
		},
		{
			Key:   "allow_terms",
			Label: "Allowed terms",
			Type:  FieldTextarea,
			Help:  "Words that are fine in your channel: a line containing one is never flagged by the checks above or your blocked terms. Cannot override the safety floor.",
		},
	},
}
