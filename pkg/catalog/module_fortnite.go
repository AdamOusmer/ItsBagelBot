// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var fortniteStatsTokens = []string{
	"player",
	"window",
	"wins",
	"matches",
	"kills",
	"kd",
	"winrate",
	"solowins",
	"solomatches",
	"solokd",
	"duowins",
	"duomatches",
	"duokd",
	"squadwins",
	"squadmatches",
	"squadkd",
}

var fortniteStatsSamples = map[string]string{
	"player":       "Ninja",
	"window":       "lifetime",
	"wins":         "301",
	"matches":      "6232",
	"kills":        "21679",
	"kd":           "3.66",
	"winrate":      "4.83",
	"solowins":     "120",
	"solomatches":  "2400",
	"solokd":       "3.2",
	"duowins":      "90",
	"duomatches":   "1900",
	"duokd":        "3.8",
	"squadwins":    "91",
	"squadmatches": "1932",
	"squadkd":      "4.1",
}

var fortniteSeasonSamples = map[string]string{
	"player":       "Ninja",
	"window":       "season",
	"wins":         "10",
	"matches":      "21",
	"kills":        "163",
	"kd":           "14.8",
	"winrate":      "47.6",
	"solowins":     "4",
	"solomatches":  "7",
	"solokd":       "12.0",
	"duowins":      "3",
	"duomatches":   "9",
	"duokd":        "9.2",
	"squadwins":    "3",
	"squadmatches": "5",
	"squadkd":      "21.5",
}

var fortniteSessionTokens = []string{"player", "wins", "matches", "kills", "kd", "winrate"}

var fortniteSessionSamples = map[string]string{
	"player":  "Ninja",
	"wins":    "3",
	"matches": "12",
	"kills":   "48",
	"kd":      "5.33",
	"winrate": "25.0",
}

var fortniteModule = ModuleDef{
	ID:             ModFortnite,
	Label:          "Fortnite Stats",
	Tagline:        "Fortnite BR stats and the daily item shop in chat.",
	Description:    "One command, four looks: !fn shows a player's all-time wins, matches, kills, K/D and win rate with a solo/duo/squad breakdown; !fn season shows the same for the current season (the bot tracks season rollovers automatically); !fn session shows wins, kills and K/D since the stream started, snapshotting your standing the moment you go live; !fn store lists what is in today's item shop. The squashed forms !fnstats, !fnseason, !fnsession and !fnstore work too. Link your Epic display name below. Viewers can also name any player, e.g. \"!fn Ninja\"; !fn session always tracks your linked account. PlayStation and Xbox name lookups are not supported yet.",
	Category:       "Stats",
	DefaultEnabled: false,
	Replies: []Reply{
		{
			Key:            "stats",
			Label:          "!fn",
			Tagline:        "All-time Battle Royale stats: !fn, !fn stats or !fnstats.",
			Event:          "!fn",
			Command:        "fn",
			EnableKey:      "statsEnabled",
			MessageKey:     "statsMessage",
			DefaultMessage: "{player} all time: {wins} wins in {matches} matches · {winrate}% WR · {kills} kills · {kd} K/D · solo {solowins}W / duo {duowins}W / squad {squadwins}W",
			Tokens:         ReplyTokens(fortniteStatsTokens, fortniteStatsSamples, "fortnite.stats"),
		},
		{
			Key:            "season",
			Label:          "!fn season",
			Tagline:        "Current-season stats (also !fnseason); season rollovers are tracked automatically.",
			Event:          "!fn season",
			Command:        "fn season",
			EnableKey:      "seasonEnabled",
			MessageKey:     "seasonMessage",
			DefaultMessage: "{player} this season: {wins} wins in {matches} matches · {winrate}% WR · {kills} kills · {kd} K/D · solo {solowins}W / duo {duowins}W / squad {squadwins}W",
			Tokens:         ReplyTokens(fortniteStatsTokens, fortniteSeasonSamples, ""),
		},
		{
			Key:            "session",
			Label:          "!fn session",
			Tagline:        "Wins, kills and K/D since the stream started (also !fnsession).",
			Event:          "!fn session",
			Command:        "fn session",
			EnableKey:      "sessionEnabled",
			MessageKey:     "sessionMessage",
			DefaultMessage: "{player} this stream: {wins} wins in {matches} matches · {winrate}% WR · {kills} kills · {kd} K/D",
			Tokens:         ReplyTokens(fortniteSessionTokens, fortniteSessionSamples, ""),
		},
		{
			Key:            "store",
			Label:          "!fn store",
			Tagline:        "Today's item-shop rotation (also !fnstore).",
			Event:          "!fn store",
			Command:        "fn store",
			EnableKey:      "storeEnabled",
			MessageKey:     "storeMessage",
			DefaultMessage: "Item Shop {date}: {items}",
			Tokens: ReplyTokens([]string{"date", "count", "items"}, map[string]string{
				"date":  "2026-07-09",
				"count": "38",
				"items": "Peely Bundle (2800), Renegade Raider (1200), Floss (500) +35 more",
			}, "fortnite.store"),
		},
	},
	Settings: []Field{
		{
			Key:         "account",
			Label:       "Linked account name",
			Type:        FieldText,
			Placeholder: "Your Epic display name",
			Help:        "Default player for the stats commands. Leave blank to use your Twitch username.",
		},
		{
			Key:         "accountType",
			Label:       "Account platform",
			Type:        FieldSelect,
			Placeholder: "epic",
			Options: []FieldOption{
				{Value: "epic", Label: "Epic Games"},
				{Value: "psn", Label: "PlayStation (coming later)"},
				{Value: "xbl", Label: "Xbox Live (coming later)"},
			},
			Help: "Only Epic display names resolve right now; PlayStation and Xbox lookups come later. Console players: your Epic display name works.",
		},
		linkedOnlyField,
	},
	Commands: []CommandInfo{
		{Trigger: "!fn", EnableKey: "statsEnabled", Summary: "Look up Fortnite Battle Royale stats or a subcommand."},
		{Trigger: "!fnstats", Aliases: []string{"!fortnitestats"}, EnableKey: "statsEnabled", Summary: "Look up all-time Fortnite Battle Royale stats."},
		{Trigger: "!fnseason", EnableKey: "seasonEnabled", Summary: "Look up current-season Fortnite stats."},
		{Trigger: "!fnsession", EnableKey: "sessionEnabled", Summary: "Show Fortnite stats since the stream started."},
		{Trigger: "!fnstore", Aliases: []string{"!itemshop", "!fnshop"}, EnableKey: "storeEnabled", Summary: "Show today's Fortnite item shop."},
	},
}
