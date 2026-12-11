// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import (
	"slices"
	"time"

	"ItsBagelBot/internal/domain/voiceplan"
)

type RuntimeKind string

const (
	RuntimeCore    RuntimeKind = "core"
	RuntimeDefault RuntimeKind = "default"
	RuntimeOptIn   RuntimeKind = "opt-in"
)

type RuntimeCommand struct {
	Name          string
	Aliases       []string
	Perm          Perm
	Cooldown      time.Duration
	UserCooldown  time.Duration
	LiveOnly      bool
	NumericSuffix bool
	Yield         bool
}

type RuntimeModule struct {
	Key           string
	Name          string
	Kind          RuntimeKind
	Beta          bool
	Alpha         bool
	Trial         bool
	ProtectReplay bool
	Commands      []RuntimeCommand
}

func (m RuntimeModule) Command(name string) (RuntimeCommand, bool) {
	i := slices.IndexFunc(m.Commands, func(c RuntimeCommand) bool { return c.Name == name })
	if i < 0 {
		return RuntimeCommand{}, false
	}
	return m.Commands[i], true
}

func RuntimeModules() []RuntimeModule { return slices.Clone(runtimeModules) }

func RuntimeModuleByKey(key string) (RuntimeModule, bool) {
	i := slices.IndexFunc(runtimeModules, func(m RuntimeModule) bool { return m.Key == key })
	if i < 0 {
		return RuntimeModule{}, false
	}
	return runtimeModules[i], true
}

func rc(name string, perm Perm, cooldown time.Duration, aliases ...string) RuntimeCommand {
	return RuntimeCommand{Name: name, Aliases: aliases, Perm: perm, Cooldown: cooldown}
}

func live(c RuntimeCommand) RuntimeCommand {
	c.LiveOnly = true
	return c
}

func yields(c RuntimeCommand) RuntimeCommand {
	c.Yield = true
	return c
}

func userCooldown(c RuntimeCommand, d time.Duration) RuntimeCommand {
	c.UserCooldown = d
	return c
}

func named(name string, kind RuntimeKind, commands ...RuntimeCommand) RuntimeModule {
	return RuntimeModule{Key: name, Name: name, Kind: kind, Commands: commands}
}

func unnamed(key string, commands ...RuntimeCommand) RuntimeModule {
	return RuntimeModule{Key: key, Kind: RuntimeCore, Commands: commands}
}

func perCommand(cooldown time.Duration, commands ...RuntimeCommand) []RuntimeCommand {
	for i := range commands {
		commands[i].Cooldown = cooldown
	}
	return commands
}

const (
	lookupCooldown = 15 * time.Second
	statsCooldown  = 10 * time.Second
	shortCooldown  = 5 * time.Second

	DrawCheckCooldown  = statsCooldown
	DrawWinnerCooldown = shortCooldown
)

var runtimeModules = []RuntimeModule{
	unnamed("core",
		rc("ping", PermEveryone, 0),
		rc("itsbagelbot", PermEveryone, 0),
	),
	named("personality", RuntimeDefault, perCommand(lookupCooldown,
		rc("bagels", PermEveryone, 0, "fed", "bagelcount"),
		rc("bagelboard", PermEveryone, 0, "feedboard", "bagellb"),
	)...),
	named("cmd", RuntimeDefault,
		rc("cmd", PermEveryone, 0, "cmds", "command", "commands"),
	),
	unnamed("streameditors",
		rc("title", PermLeadMod, shortCooldown, "settitle"),
		rc("game", PermLeadMod, shortCooldown, "setgame"),
		rc("tags", PermLeadMod, shortCooldown, "settags"),
		live(rc("commercial", PermLeadMod, 30*time.Second, "ad")),
		live(rc("marker", PermLeadMod, statsCooldown)),
	),
	unnamed("clip",
		func() RuntimeCommand {
			c := live(rc("clip", PermEveryone, lookupCooldown))
			c.NumericSuffix = true
			return c
		}(),
	),
	unnamed(voiceplan.ChatCommand,
		userCooldown(yields(live(rc(voiceplan.ChatCommand, PermEveryone, 0))), voiceplan.ChatDefaultUserCooldown*time.Second),
	),
	unnamed("followage",
		rc("followage", PermEveryone, lookupCooldown),
		rc("accountage", PermEveryone, lookupCooldown),
	),
	unnamed("uptime",
		rc("uptime", PermEveryone, lookupCooldown),
	),
	unnamed("live"),
	{Key: "channelfeed", Kind: RuntimeCore, Alpha: true, ProtectReplay: true},
	{Key: "alertvoice", Kind: RuntimeCore, ProtectReplay: true},
	named("shoutout", RuntimeOptIn),
	named("alerts", RuntimeDefault),
	{Key: "automations", Name: "automations", Kind: RuntimeOptIn, Beta: true},
	{Key: "automod", Name: "automod", Kind: RuntimeDefault, Beta: true},
	{Key: "channelpoints", Name: "channelpoints", Kind: RuntimeOptIn, ProtectReplay: true},
	{Key: "govee", Name: "govee", Kind: RuntimeOptIn, ProtectReplay: true},
	named("triggers", RuntimeOptIn),
	named("emoteplay", RuntimeOptIn),
	named("moderation", RuntimeDefault,
		rc("nuke", PermMod, shortCooldown),
	),
	named("urchin", RuntimeOptIn, perCommand(shortCooldown,
		rc("bw", PermEveryone, 0, "bedwars"),
		rc("daily", PermEveryone, 0, "bwdaily"),
		rc("weekly", PermEveryone, 0, "bwweekly"),
		rc("monthly", PermEveryone, 0, "bwmonthly"),
		rc("bwstats", PermEveryone, 0),
		rc("sniper", PermEveryone, 0, "urchin"),
		rc("bwtag", PermEveryone, 0, "bwtags"),
		rc("tagdescription", PermEveryone, 0),
	)...),
	{Key: "mcsr", Name: "mcsr", Kind: RuntimeOptIn, ProtectReplay: true, Commands: perCommand(statsCooldown,
		rc("elo", PermEveryone, 0, "mcsr", "ranked"),
		rc("session", PermEveryone, 0, "mcsrsession"),
		rc("lastmatch", PermEveryone, 0, "rankedmatch"),
		rc("record", PermEveryone, 0, "matchrecord"),
		rc("lb", PermEveryone, 0, "rankedlb", "mcsrlb"),
		rc("race", PermEveryone, 0, "weeklyrace"),
		rc("pb", PermEveryone, 0, "personalbest"),
		rc("pace", PermEveryone, 0, "pacesession", "splits"),
		rc("nethers", PermEveryone, 0, "nph"),
		rc("lastfort", PermEveryone, 0, "lastpace", "previousfort"),
	)},
	{Key: "fortnite", Name: "fortnite", Kind: RuntimeOptIn, ProtectReplay: true, Commands: perCommand(statsCooldown,
		rc("fn", PermEveryone, 0),
		rc("fnstats", PermEveryone, 0, "fortnitestats"),
		rc("fnseason", PermEveryone, 0),
		rc("fnsession", PermEveryone, 0),
		rc("fnstore", PermEveryone, 0, "itemshop", "fnshop"),
	)},
	named("codm", RuntimeOptIn, perCommand(statsCooldown,
		rc("codm", PermEveryone, 0, "codmprofile", "codmrank"),
	)...),
	named("clashroyale", RuntimeOptIn, perCommand(statsCooldown,
		rc("cr", PermEveryone, 0),
		rc("crstats", PermEveryone, 0, "clashroyale"),
		rc("crdecks", PermEveryone, 0, "crdeck"),
		rc("crranked", PermEveryone, 0, "crpol"),
		rc("crroad", PermEveryone, 0, "crtrophy"),
	)...),
	named("valorant", RuntimeOptIn, perCommand(statsCooldown,
		rc("val", PermEveryone, 0),
		rc("valrank", PermEveryone, 0),
		rc("valrecord", PermEveryone, 0),
		rc("valmatches", PermEveryone, 0, "valhistory"),
		rc("valaccount", PermEveryone, 0, "valwho"),
		rc("vallb", PermEveryone, 0, "valleaderboard"),
		rc("valshop", PermEveryone, 0, "valrotation"),
	)...),
	named("giveaway", RuntimeOptIn,
		rc("giveaway", PermEveryone, 0),
		rc("reroll", PermMod, 0),
	),
	named("raffle", RuntimeOptIn,
		rc("raffle", PermEveryone, 0),
		rc("sraffle", PermEveryone, 0, "singleraffle"),
		rc("mraffle", PermEveryone, 0, "multiraffle"),
		rc("cancelraffle", PermEveryone, 0),
	),
	named("draw", RuntimeCore,
		yields(rc("join", PermEveryone, 0)),
		yields(rc("enter", PermEveryone, 0, "ticket")),
		userCooldown(yields(rc("check", PermEveryone, 0)), DrawCheckCooldown),
		yields(rc("claim", PermEveryone, 0)),
		yields(rc("winner", PermEveryone, DrawWinnerCooldown)),
	),
	named("queue", RuntimeOptIn,
		rc("queue", PermEveryone, 0),
		rc("join", PermEveryone, 0),
		rc("leave", PermEveryone, 0),
		rc("list", PermEveryone, shortCooldown, "queuelist"),
	),
	named("quotes", RuntimeOptIn,
		rc("quote", PermEveryone, 0, "quotes"),
		rc("quoteadd", PermEveryone, 0, "addquote"),
	),
	named("loyalty", RuntimeOptIn,
		rc("points", PermEveryone, shortCooldown),
		rc("setpoints", PermMod, 0),
		rc("watchtime", PermEveryone, shortCooldown),
		rc("leaderboard", PermEveryone, statsCooldown, "top"),
		rc("freeze", PermMod, 0),
		rc("unfreeze", PermMod, 0),
	),
	named("gamble", RuntimeOptIn,
		rc("gamble", PermEveryone, 0),
	),
	named("duel", RuntimeOptIn,
		rc("duel", PermEveryone, 0),
	),
	named("time", RuntimeOptIn,
		rc("time", PermEveryone, lookupCooldown),
	),
	{Key: "songqueue", Name: "songqueue", Kind: RuntimeOptIn, ProtectReplay: true, Commands: []RuntimeCommand{
		rc("sr", PermEveryone, shortCooldown, "songrequest", "songreq"),
		rc("song", PermEveryone, shortCooldown, "current", "nowplaying", "np"),
		rc("skip", PermMod, 0, "next"),
		rc("clear", PermMod, 0),
		rc("remove", PermEveryone, 0),
		rc("srlist", PermEveryone, shortCooldown, "songlist"),
	}},
	{Key: "trial", Name: "trial", Kind: RuntimeCore, Trial: true, Commands: []RuntimeCommand{
		rc("ign", PermEveryone, 0),
		rc("event", PermEveryone, 0),
		rc("drop", PermEveryone, 0, "drops"),
		rc("cape", PermEveryone, 0),
		rc("socials", PermEveryone, 0),
		rc("twitter", PermEveryone, 0, "x"),
		rc("youtube", PermEveryone, 0, "yt"),
		rc("tiktok", PermEveryone, 0),
		rc("instagram", PermEveryone, 0, "ig"),
		rc("schedule", PermEveryone, 0),
		rc("merch", PermEveryone, 0),
		rc("sens", PermEveryone, 0, "settings", "crosshair"),
		rc("specs", PermEveryone, 0, "setup", "pc"),
		rc("prime", PermEveryone, 0, "sub"),
		rc("lurk", PermEveryone, 0),
		rc("unlurk", PermEveryone, 0),
	}},
}
