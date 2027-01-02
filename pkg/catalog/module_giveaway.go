// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var giveawayModule = ModuleDef{
	ID:             ModGiveaway,
	Label:          "Giveaways",
	Tagline:        "Draw item prizes for your viewers.",
	Description:    "Open entries in chat, draw winners and track claims and prize delivery.",
	Category:       "Play",
	Href:           "/giveaways",
	DefaultEnabled: false,
	Settings: []Field{
		{Key: "defaultPrize", Label: "Default prize", Type: FieldText},
		{Key: "winners", Label: "Default winners", Type: FieldNumber},
		{Key: "windowSeconds", Label: "Entry window (seconds)", Type: FieldNumber},
		{Key: "claimSeconds", Label: "Claim window (seconds)", Type: FieldNumber, Help: "Use 0 to turn off claims."},
		{Key: "rerollNoShows", Label: "Automatically reroll no-shows", Type: FieldToggle},
		{Key: "openedEnabled", Label: "Opening line", Type: FieldToggle, DefaultOn: true},
		{Key: "wonEnabled", Label: "Winner line", Type: FieldToggle, DefaultOn: true},
		{Key: "noShowEnabled", Label: "No-show line", Type: FieldToggle, DefaultOn: true},
		{Key: "refusalEnabled", Label: "Entry refusal line", Type: FieldToggle, DefaultOn: giveawayLimits.RefusalEnabled},
		{Key: "openedMessage", Label: "Opening message", Type: FieldTextarea, Placeholder: "Giveaway: {giveaway:prize} | Winners: {giveaway:count} | Time: {giveaway:left}. Type !join."},
		{Key: "wonMessage", Label: "Winner message", Type: FieldTextarea, Placeholder: "{giveaway:targets} won {giveaway:prize}!"},
		{Key: "defaultPreset", Label: "Default preset", Type: FieldSelect, Hidden: true},
		{Key: "presets", Label: "Rule presets", Type: FieldTextarea, Hidden: true},
	},
	Replies: []Reply{
		{
			Key:            "opened",
			Label:          "Opening line",
			Tagline:        "When entries open.",
			Event:          "!giveaway start",
			EnableKey:      "openedEnabled",
			MessageKey:     "openedMessage",
			DefaultMessage: "Giveaway: {giveaway:prize} | Winners: {giveaway:count} | Time: {giveaway:left}. Type !join.",
			Tokens: ReplyTokens([]string{"prize", "count", "left", "mins", "requirements"}, map[string]string{
				"prize": "a game key", "count": "3", "left": "3 min", "mins": "3", "requirements": "Followers only",
			}, ""),
		},
		{
			Key:            "won",
			Label:          "Winner line",
			Tagline:        "When the draw names its winners.",
			Event:          "!giveaway draw",
			EnableKey:      "wonEnabled",
			MessageKey:     "wonMessage",
			DefaultMessage: "{giveaway:targets} won {giveaway:prize}!",
			Tokens:         ReplyTokens([]string{"targets", "prize", "count", "claim"}, map[string]string{"targets": "@viewer", "prize": "a game key", "count": "1", "claim": "2 min"}, ""),
		},
	},
	Commands: []CommandInfo{
		{Trigger: "!giveaway start [preset] [prize]", Summary: "Open a giveaway with an optional preset and prize.", Perm: PermMod},
		{Trigger: "!giveaway draw", Summary: "Close entries and draw winners.", Perm: PermMod},
		{Trigger: "!giveaway cancel", Summary: "Cancel the open giveaway.", Perm: PermMod},
		{Trigger: "!reroll [slot]", Summary: "Replace a candidate or reroll all no-shows.", Perm: PermMod},
		{Trigger: "!join", Summary: "Enter the open giveaway."},
		{Trigger: "!enter", Aliases: []string{"!ticket"}, Summary: "Enter the open giveaway with an alternate trigger."},
		{Trigger: "!check", Summary: "Check giveaway eligibility."},
		{Trigger: "!claim", Summary: "Claim a winning slot."},
		{Trigger: "!winner", Summary: "Show the latest giveaway winners."},
	},
}
