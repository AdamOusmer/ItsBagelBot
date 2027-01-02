// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var clashroyaleModule = ModuleDef{
	ID:             ModClashroyale,
	Label:          "Clash Royale Stats",
	Tagline:        "Clash Royale profiles, decks and Path of Legends standing in chat.",
	Description:    "One command, four looks: !cr shows a player's lifetime profile (level, win/loss record, win rate, three-crown wins, clan); !cr decks lists their current battle deck with the average elixir cost; !cr ranked shows their Path of Legends standing (falling back to legacy league seasons for older accounts); !cr road shows their trophy-road record and arena. The squashed forms !crstats, !crdecks, !crranked and !crroad work too. Link your player tag below. Clash Royale has no name lookup, so a tag like #P2LQ0GR is required. Viewers can also name any tag, e.g. \"!cr #P2LQ0GR\".",
	Category:       "Stats",
	DefaultEnabled: false,
	Replies: []Reply{
		{
			Key:            "stats",
			Label:          "!cr",
			Tagline:        "Lifetime profile: !cr, !cr stats or !crstats.",
			Event:          "!cr",
			Command:        "cr",
			EnableKey:      "statsEnabled",
			MessageKey:     "statsMessage",
			DefaultMessage: "{player} · level {level} · {wins}W/{losses}L · {winrate}% WR · {crowns} three-crowns · {clan}",
			Tokens: ReplyTokens([]string{"player", "tag", "level", "wins", "losses", "draws", "battles", "winrate", "crowns", "challengemax", "donations", "totaldonations", "clan", "favcard"}, map[string]string{
				"player": "Bagel", "tag": "#P2LQ0GR", "level": "62", "wins": "600", "losses": "300", "draws": "100",
				"battles": "1000", "winrate": "60", "crowns": "120", "challengemax": "12", "donations": "50",
				"totaldonations": "10000", "clan": "Bakery", "favcard": "Knight",
			}, ""),
		},
		{
			Key:            "decks",
			Label:          "!cr decks",
			Tagline:        "The current battle deck with its average elixir (also !crdecks).",
			Event:          "!cr decks",
			Command:        "cr decks",
			EnableKey:      "decksEnabled",
			MessageKey:     "decksMessage",
			DefaultMessage: "{player}'s deck ({count}/8): {cards} · avg elixir {elixir}",
			Tokens: ReplyTokens([]string{"player", "tag", "cards", "support", "elixir", "count"}, map[string]string{
				"player":  "Bagel",
				"tag":     "#P2LQ0GR",
				"cards":   "Knight, Archers, Goblins, Giant, P.E.K.K.A, Minions, Fireball, Cannon",
				"support": "Tower Troop", "elixir": "3.75", "count": "8",
			}, ""),
		},
		{
			Key:            "ranked",
			Label:          "!cr ranked",
			Tagline:        "Path of Legends standing (also !crranked); legacy league seasons fill in for older records.",
			Event:          "!cr ranked",
			Command:        "cr ranked",
			EnableKey:      "rankedEnabled",
			MessageKey:     "rankedMessage",
			DefaultMessage: "{player} Path of Legends: league {league} · {trophies} trophies · rank #{rank} · best {besttrophies}",
			Tokens: ReplyTokens([]string{"player", "tag", "league", "trophies", "rank", "prevleague", "prevtrophies", "bestleague", "besttrophies", "bestrank"}, map[string]string{
				"player": "Bagel", "tag": "#P2LQ0GR", "league": "10", "trophies": "2100", "rank": "321",
				"prevleague": "10", "prevtrophies": "2050", "bestleague": "10", "besttrophies": "2400", "bestrank": "42",
			}, ""),
		},
		{
			Key:            "road",
			Label:          "!cr road",
			Tagline:        "Trophy-road record and arena (also !crroad).",
			Event:          "!cr road",
			Command:        "cr road",
			EnableKey:      "roadEnabled",
			MessageKey:     "roadMessage",
			DefaultMessage: "{player}: {trophies} trophies · best {besttrophies} · {arena}",
			Tokens:         ReplyTokens([]string{"player", "tag", "trophies", "besttrophies", "arena"}, map[string]string{"player": "Bagel", "tag": "#P2LQ0GR", "trophies": "9123", "besttrophies": "9345", "arena": "Legendary Arena"}, ""),
		},
	},
	Settings: []Field{
		{
			Key:         "account",
			Label:       "Linked player tag",
			Type:        FieldText,
			Placeholder: "#P2LQ0GR",
			Help:        "Default player for every command. Clash Royale has no name lookup, so this must be a player tag; leave blank only if you always type one.",
		},
		linkedOnlyField,
	},
	Commands: []CommandInfo{
		{Trigger: "!cr", EnableKey: "statsEnabled", Summary: "Look up a Clash Royale profile or a subcommand."},
		{Trigger: "!crstats", Aliases: []string{"!clashroyale"}, EnableKey: "statsEnabled", Summary: "Look up a Clash Royale lifetime profile."},
		{Trigger: "!crdecks", Aliases: []string{"!crdeck"}, EnableKey: "decksEnabled", Summary: "Show the current Clash Royale battle deck."},
		{Trigger: "!crranked", Aliases: []string{"!crpol"}, EnableKey: "rankedEnabled", Summary: "Show Path of Legends standing."},
		{Trigger: "!crroad", Aliases: []string{"!crtrophy"}, EnableKey: "roadEnabled", Summary: "Show Trophy Road record and arena."},
	},
}
