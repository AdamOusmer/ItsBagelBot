// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var valorantModule = ModuleDef{
	ID:             ModValorant,
	Label:          "Valorant Stats",
	Tagline:        "Valorant ranks, match history, leaderboards and the daily shop rotation in chat.",
	Description:    "One command, six looks: !val shows a player's competitive standing (tier, RR, last game's RR change, peak tier); !val record totals the ranked games and wins on their account; !val matches lists their recent ranked games as agent K/D/A results; !val account shows who a Riot ID resolves to, with their account level; !val lb prints the top 10 of any regional leaderboard, PC or console; !val shop shows today's global skin rotation with VP prices and the reset countdown. The squashed forms !valrank, !valrecord, !valmatches, !valaccount, !vallb and !valshop work too. Link your Riot ID below (\"Name#Tag\"). Viewers can also name any player, e.g. \"!val Frosty#EUW1\", and add a shard or ladder anywhere in the line to scope that one lookup (\"!val eu Frosty#EUW1\", \"!val lb console ap\"). Leave the region blank and the bot detects the shard from the account itself.",
	Category:       "Stats",
	DefaultEnabled: false,
	Replies: []Reply{
		{
			Key:            "rank",
			Label:          "!val",
			Tagline:        "Competitive standing: !val, !val rank or !valrank.",
			Event:          "!val",
			Command:        "val",
			EnableKey:      "rankEnabled",
			MessageKey:     "rankMessage",
			DefaultMessage: "{player} · {tier} · {rr} RR ({lastchange}) · peak {peaktier}",
			Tokens: ReplyTokens([]string{"player", "region", "tier", "elo", "rr", "lastchange", "peaktier", "placement"}, map[string]string{
				"player": "Frosty#EUW1", "region": "eu", "tier": "Immortal 2", "elo": "1832", "rr": "67",
				"lastchange": "-12", "peaktier": "Immortal 1", "placement": "513",
			}, ""),
		},
		{
			Key:            "record",
			Label:          "!val record",
			Tagline:        "Ranked games and wins on the account (also !valrecord).",
			Event:          "!val record",
			Command:        "val record",
			EnableKey:      "recordEnabled",
			MessageKey:     "recordMessage",
			DefaultMessage: "{player} · {games} ranked games · {wins} wins ({winrate}%)",
			Tokens: ReplyTokens([]string{"player", "region", "games", "wins", "winrate"}, map[string]string{
				"player": "Frosty#EUW1", "region": "eu", "games": "412", "wins": "231", "winrate": "56",
			}, ""),
		},
		{
			Key:            "matches",
			Label:          "!val matches",
			Tagline:        "Recent ranked games (also !valmatches).",
			Event:          "!val matches",
			Command:        "val matches",
			EnableKey:      "matchesEnabled",
			MessageKey:     "matchesMessage",
			DefaultMessage: "{player}'s last {count}: {matches}",
			Tokens: ReplyTokens([]string{"player", "region", "count", "matches", "lastago"}, map[string]string{
				"player": "Frosty#EUW1", "region": "eu", "count": "2",
				"matches": "Jett 20/14/7 win on Haven, Omen 9/17/3 loss on Ascent", "lastago": "2h ago",
			}, ""),
		},
		{
			Key:            "account",
			Label:          "!val account",
			Tagline:        "Who an ID resolves to, with account level (also !valaccount).",
			Event:          "!val account",
			Command:        "val account",
			EnableKey:      "accountEnabled",
			MessageKey:     "accountMessage",
			DefaultMessage: "{player} · account level {level}",
			Tokens: ReplyTokens([]string{"player", "puuid", "region", "level", "card", "title"}, map[string]string{
				"player": "Frosty#EUW1", "puuid": "a1b2c3d4-05e6-47f8-89a0-b1c2d3e4f5a6",
				"region": "eu", "level": "142", "card": "Silver Card", "title": "Radiant",
			}, ""),
		},
		{
			Key:            "board",
			Label:          "!val lb",
			Tagline:        "Regional top 10, PC or console (also !vallb).",
			Event:          "!val lb",
			Command:        "val lb",
			EnableKey:      "boardEnabled",
			MessageKey:     "boardMessage",
			DefaultMessage: "{board}: {entries}",
			Tokens: ReplyTokens([]string{"player", "board", "count", "entries"}, map[string]string{
				"player": "Frosty#EUW1", "board": "ap/console", "count": "2",
				"entries": "#4 Zekken#5221 (431 RR), #5 Frosty#EUW1 (402 RR)",
			}, ""),
		},
		{
			Key:            "shop",
			Label:          "!val shop",
			Tagline:        "Today's global skin rotation with reset countdown (also !valshop).",
			Event:          "!val shop",
			Command:        "val shop",
			EnableKey:      "shopEnabled",
			MessageKey:     "shopMessage",
			DefaultMessage: "Daily rotation ({count}): {items} · resets in {reset}",
			Tokens: ReplyTokens([]string{"count", "items", "reset"}, map[string]string{
				"count": "2", "items": "Reaver Vandal (1775 VP), Ion Frenzy (875 VP)", "reset": "2h 30m",
			}, ""),
		},
	},
	Settings: []Field{
		{
			Key:         "account",
			Label:       "Linked Riot ID",
			Type:        FieldText,
			Placeholder: "Frosty#EUW1",
			Help:        "Default player for every command, as \"Name#Tag\". Valorant has no name-only lookup, so the #tag is required.",
		},
		{
			Key:         "region",
			Label:       "Region shard",
			Type:        FieldText,
			Placeholder: "eu",
			Help:        "na, eu, ap, kr, br or latam. Leave blank and the bot detects the shard from the account itself.",
		},
		{
			Key:         "platform",
			Label:       "Ladder",
			Type:        FieldSelect,
			Placeholder: "pc",
			Options: []FieldOption{
				{Value: "pc", Label: "PC"},
				{Value: "console", Label: "Console"},
			},
			Help: "Ranks and leaderboards are tracked as separate ladders per platform; blank means PC.",
		},
		linkedOnlyField,
	},
	Commands: []CommandInfo{
		{Trigger: "!val", EnableKey: "rankEnabled", Summary: "Look up Valorant competitive standing or a subcommand."},
		{Trigger: "!valrank", EnableKey: "rankEnabled", Summary: "Look up Valorant competitive rank and RR."},
		{Trigger: "!valrecord", EnableKey: "recordEnabled", Summary: "Show Valorant ranked games and win rate."},
		{Trigger: "!valmatches", Aliases: []string{"!valhistory"}, EnableKey: "matchesEnabled", Summary: "Show recent Valorant ranked matches."},
		{Trigger: "!valaccount", Aliases: []string{"!valwho"}, EnableKey: "accountEnabled", Summary: "Show Riot account details and level."},
		{Trigger: "!vallb", Aliases: []string{"!valleaderboard"}, EnableKey: "boardEnabled", Summary: "Show the regional Valorant top 10 leaderboard."},
		{Trigger: "!valshop", Aliases: []string{"!valrotation"}, EnableKey: "shopEnabled", Summary: "Show today's Valorant daily skin rotation."},
	},
}
