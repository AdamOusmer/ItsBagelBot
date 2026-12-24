// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var personalityModule = ModuleDef{
	ID:             ModPersonality,
	Label:          "Bot Personality",
	Tagline:        "The bot's own voice: reacts to praise, pets, insults and bagel feeds.",
	Description:    `The bot reacts to chat on its own: thank praise, shrug off insults, enjoy pets, count bagel feeds, flip coins, keep a mood for the stream, and drop a bagel fun fact when someone @-mentions it. Viewers can check their feeding rank with !bagels and the leaderboard with !bagelboard. The script is built in, nothing to configure. Switch it off to keep the bot strictly to commands.`,
	Category:       "Chat",
	DefaultEnabled: true,
	Replies:        []Reply{},
	Commands: []CommandInfo{
		{
			Trigger: "!bagels",
			Aliases: []string{"!fed", "!bagelcount"},
			Summary: "Show how many bagels you have fed the bot, and your rank.",
		},
		{
			Trigger: "!bagelboard",
			Aliases: []string{"!feedboard", "!bagellb"},
			Summary: "Show the channel's bagel feeding leaderboard.",
		},
	},
}
