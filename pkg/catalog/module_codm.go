// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var codmModule = ModuleDef{
	ID:             ModCodm,
	Label:          "CODM Profile",
	Tagline:        "Call of Duty: Mobile Global profile lookups in chat.",
	Description:    "Look up a CODM Global profile by UID or exact nickname with !codm, !codmprofile or !codmrank. The read-only profile includes level, Multiplayer rank and rating, country and short ID. Supports the CODM Global edition and does not include KD, match history or Battle Royale stats.",
	Category:       "Stats",
	DefaultEnabled: false,
	Replies: []Reply{
		{
			Key:            "profile",
			Label:          "!codm",
			Tagline:        "CODM Global profile: !codm, !codmprofile or !codmrank.",
			Event:          "!codm [UID/exact nickname]",
			Command:        "codm",
			PreviewArgs:    "iFerg",
			EnableKey:      "profileEnabled",
			MessageKey:     "profileMessage",
			DefaultMessage: "{player} · level {level} · MP {rank} · {rating} rating · {country}",
			Tokens: ReplyTokens([]string{"player", "level", "rank", "rankclass", "rating", "country", "shortid"}, map[string]string{
				"player":    "iFerg",
				"level":     "414",
				"rank":      "Master I",
				"rankclass": "21",
				"rating":    "4590",
				"country":   "US",
				"shortid":   "IFERG",
			}, ""),
		},
	},
	Settings: []Field{
		{
			Key:         "account",
			Label:       "Linked CODM account",
			Type:        FieldText,
			Placeholder: "CODM UID or exact nickname",
			Help:        "Default profile for the command. If blank, enter a CODM UID or exact nickname after !codm.",
		},
		{
			Key:   linkedOnlyField.Key,
			Label: linkedOnlyField.Label,
			Type:  linkedOnlyField.Type,
			Help:  "When on, every lookup uses your linked CODM account and ignores viewer-supplied names. Link a CODM UID or exact nickname first.",
		},
	},
	Commands: []CommandInfo{
		{
			Trigger:   "!codm",
			Aliases:   []string{"!codmprofile", "!codmrank"},
			EnableKey: "profileEnabled",
			Summary:   "Look up a CODM Global profile.",
		},
	},
}
