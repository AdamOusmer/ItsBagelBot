// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var quotesModule = ModuleDef{
	ID:               ModQuotes,
	Label:            "Quotes",
	Tagline:          "Save the best things said on stream and replay them in chat.",
	Description:      `Keep a channel quote book. Someone saves a line with !addquote the text (or !quote "the text") and the bot numbers it and stamps the save date. Anyone replays one with !quote for a random pick, !quote 12 for a specific number, or !quote ferret for a random quote containing that word. The bot answers "Quote #12: the text (2026-07-11)". Choose who is allowed to save and who may rewrite one (!quote edit 12 the fixed text) below; both default to moderators. Mods remove a mistake with !quote remove 12; numbers are never reused, so an old number keeps pointing at the same quote. The replies are fixed system text (localized to your console language).`,
	Category:         "Chat",
	DefaultEnabled:   false,
	Href:             "/quotes",
	DelegateSections: []string{"modules", "commands"},
	Replies:          []Reply{},
	Commands: []CommandInfo{
		{Trigger: "!quote", Aliases: []string{"!quotes"}, Summary: "Post a random saved quote."},
		{Trigger: "!quote <number>", Summary: "Post that exact quote."},
		{Trigger: "!quote <word>", Summary: "Post a random quote containing that word."},
		{Trigger: "!addquote <text>", Aliases: []string{"!quoteadd"}, Summary: `Save a new quote (also !quote "text"; who can save is set above); the save date is kept with it.`},
		{Trigger: "!quote edit <number> <text>", Summary: "Rewrite a saved quote in place (who can edit is set above); its number and date stay."},
		{Trigger: "!quote remove <number>", Summary: "Delete a quote; its number is retired.", Perm: PermMod},
	},
}
