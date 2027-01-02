// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

var loyaltyModule = ModuleDef{
	ID:             ModLoyalty,
	Label:          "Loyalty Points",
	Tagline:        "Viewers earn channel currency for subs, cheers and watch time.",
	Description:    `Give your community its own currency: viewers earn points for subscribing, resubscribing, gifting subs, cheering bits, and simply watching (everyone in chat earns on a 5-minute tick while you are live). Name the currency, tune every rate, and let mods grant points with !points set/add. Viewers check their standing with !points. Gamble and Duels spend this ledger and are armed from this page. They cannot run while the currency is off. Pairs with Counters and channel-point rewards that award points. Reset every viewer's points from this page.`,
	Category:       "Points",
	DefaultEnabled: false,
	Href:           "/loyalty",
	Replies:        []Reply{},
	Commands: []CommandInfo{
		{Trigger: "!points", Summary: "Check your balance and watch time."},
		{Trigger: "!watchtime", Summary: "Check your accrued watch time."},
		{Trigger: "!points give @user 500", Summary: "Give some of your own points to another viewer."},
		{Trigger: "!leaderboard", Aliases: []string{"!top"}, Summary: "Show the channel's top standings."},
		{Trigger: "!points set @user 500", Summary: "Set a viewer's balance.", Perm: PermMod},
		{Trigger: "!setpoints user 500", Summary: "Set a viewer's balance (same as !points set).", Perm: PermMod},
		{Trigger: "!points add @user 500", Summary: "Grant points to a viewer.", Perm: PermMod},
		{Trigger: "!points remove @user 500", Summary: "Remove points from a viewer.", Perm: PermMod},
		{Trigger: "!freeze", Summary: "Pause the leaderboard for up to 30 minutes.", Perm: PermMod},
		{Trigger: "!unfreeze", Summary: "Resume live standings.", Perm: PermMod},
	},
}
