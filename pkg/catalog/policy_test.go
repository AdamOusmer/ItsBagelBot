// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog_test

import (
	"maps"
	"slices"
	"testing"
	"time"

	"ItsBagelBot/internal/domain/modulevars"
	"ItsBagelBot/pkg/catalog"

	"github.com/stretchr/testify/assert"
)

func TestGiveawayLimitPins(t *testing.T) {
	l := catalog.GiveawayLimits()
	pins := []struct {
		name string
		got  any
		want any
	}{
		{"FreezeMaxMinutes", catalog.FreezeMaxMinutes, 30},
		{"MaxPoints", l.MaxPoints, 1_000_000_000},
		{"MaxWatchHours", l.MaxWatchHours, 10_000},
		{"MaxFollowDays", l.MaxFollowDays, 3650},
		{"MaxAccountDays", l.MaxAccountDays, 3650},
		{"MaxSkipDays", l.MaxSkipDays, 90},
		{"LuckMin", l.LuckMin, 100},
		{"LuckMax", l.LuckMax, 300},
		{"RefusalEnabled", l.RefusalEnabled, true},
		{"MaxWinners", l.MaxWinners, 100},
		{"RaffleMaxPrize", l.RaffleMaxPrize, 1_000_000},
		{"RaffleDefaultPrize", l.RaffleDefaultPrize, 1000},
		{"RaffleMinSeconds", l.RaffleMinSeconds, 5},
		{"RaffleDefaultSeconds", l.RaffleDefaultSeconds, 60},
		{"SplitRaffleDefaultWinners", l.SplitRaffleDefaultWinners, 3},
		{"RaffleBareMode", l.RaffleBareMode, "single"},
		{"RaffleMidCountEnabled", l.RaffleMidCountEnabled, true},
		{"GiveawayDefaultWinners", l.GiveawayDefaultWinners, 1},
		{"GiveawayEntryWindow", l.GiveawayEntryWindow, 180},
		{"GiveawayMinEntryWindow", l.GiveawayMinEntryWindow, 1},
		{"GiveawayMaxPresets", l.GiveawayMaxPresets, 10},
		{"GiveawayPresetNameMax", l.GiveawayPresetNameMax, 24},
		{"GiveawayPrizeMaxLen", l.GiveawayPrizeMaxLen, 100},
		{"ClaimWindowMin", l.ClaimWindowMin, 30},
		{"ClaimWindowMax", l.ClaimWindowMax, 900},
		{"ClaimWindowDefault", l.ClaimWindowDefault, 120},
		{"MaxOpen", l.MaxOpen, 7200},
		{"GiveawayRoundIDMaxLen", l.GiveawayRoundIDMaxLen, 36},
		{"GiveawayMaxRecentPage", l.GiveawayMaxRecentPage, 50},
	}
	for _, pin := range pins {
		t.Run(pin.name, func(t *testing.T) {
			assert.EqualValues(t, pin.want, pin.got)
		})
	}
}

func TestGiveawayRuleNumbersAreDerivedFromTheLimits(t *testing.T) {
	l := catalog.GiveawayLimits()
	want := []catalog.GiveawayRuleNumber{
		{Key: "min_points", Max: l.MaxPoints},
		{Key: "min_watch_seconds", Max: l.MaxWatchHours * 3600},
		{Key: "min_follow_days", Max: int64(l.MaxFollowDays)},
		{Key: "min_account_days", Max: int64(l.MaxAccountDays)},
		{Key: "skip_winners_days", Max: int64(l.MaxSkipDays)},
		{Key: "sub_luck_percent", Max: int64(l.LuckMax)},
	}
	assert.Equal(t, want, catalog.GiveawayRuleNumbers())
	assert.Equal(t, []string{"exclude_mods", "followers_only"}, catalog.GiveawayRuleToggles())
}

type shippedModule struct {
	kind     catalog.RuntimeKind
	beta     bool
	alpha    bool
	trial    bool
	replay   bool
	commands []shippedCommand
}

type shippedCommand struct {
	name     string
	perm     catalog.Perm
	cooldown time.Duration
	user     time.Duration
	live     bool
	yield    bool
	numeric  bool
	aliases  []string
}

func sc(name string, perm catalog.Perm, cooldown time.Duration, aliases ...string) shippedCommand {
	return shippedCommand{name: name, perm: perm, cooldown: cooldown, aliases: aliases}
}

func (c shippedCommand) liveOnly() shippedCommand {
	c.live = true
	return c
}

func (c shippedCommand) yields() shippedCommand {
	c.yield = true
	return c
}

func (c shippedCommand) numericSuffix() shippedCommand {
	c.numeric = true
	return c
}

func (c shippedCommand) userCooldown(d time.Duration) shippedCommand {
	c.user = d
	return c
}

func (m shippedModule) betaGated() shippedModule {
	m.beta = true
	return m
}

func (m shippedModule) alphaGated() shippedModule {
	m.alpha = true
	return m
}

func (m shippedModule) trialOrigin() shippedModule {
	m.trial = true
	return m
}

func (m shippedModule) protectReplay() shippedModule {
	m.replay = true
	return m
}

func mod(kind catalog.RuntimeKind, commands ...shippedCommand) shippedModule {
	return shippedModule{kind: kind, commands: commands}
}

const (
	everyone = catalog.PermEveryone
	mods     = catalog.PermMod
	leadMod  = catalog.PermLeadMod

	short   = 5 * time.Second
	stats   = 10 * time.Second
	lookup  = 15 * time.Second
	advert  = 30 * time.Second
	core    = catalog.RuntimeCore
	deflt   = catalog.RuntimeDefault
	optIn   = catalog.RuntimeOptIn
	noDelay = time.Duration(0)
)

var shippedContract = map[string]shippedModule{
	"core": mod(core, sc("ping", everyone, noDelay), sc("itsbagelbot", everyone, noDelay)),
	"personality": mod(deflt,
		sc("bagels", everyone, lookup, "fed", "bagelcount"), sc("bagelboard", everyone, lookup, "feedboard", "bagellb"),
	),
	"cmd": mod(deflt, sc("cmd", everyone, noDelay, "cmds", "command", "commands")),
	"streameditors": mod(core,
		sc("title", leadMod, short, "settitle"), sc("game", leadMod, short, "setgame"), sc("tags", leadMod, short, "settags"),
		sc("commercial", leadMod, advert, "ad").liveOnly(), sc("marker", leadMod, stats).liveOnly(),
	),
	"clip":          mod(core, sc("clip", everyone, lookup).liveOnly().numericSuffix()),
	"tts":           mod(core, sc("tts", everyone, noDelay).liveOnly().yields().userCooldown(advert)),
	"followage":     mod(core, sc("followage", everyone, lookup), sc("accountage", everyone, lookup)),
	"uptime":        mod(core, sc("uptime", everyone, lookup)),
	"live":          mod(core),
	"channelfeed":   mod(core).protectReplay().alphaGated(),
	"alertvoice":    mod(core).protectReplay(),
	"shoutout":      mod(optIn),
	"alerts":        mod(deflt),
	"automations":   mod(optIn).betaGated(),
	"channelpoints": mod(optIn).protectReplay(),
	"govee":         mod(optIn).protectReplay(),
	"triggers":      mod(optIn),
	"emoteplay":     mod(optIn),
	"moderation":    mod(deflt, sc("nuke", mods, short)),
	"urchin": mod(optIn,
		sc("bw", everyone, short, "bedwars"),
		sc("daily", everyone, short, "bwdaily"), sc("weekly", everyone, short, "bwweekly"), sc("monthly", everyone, short, "bwmonthly"),
		sc("bwstats", everyone, short), sc("sniper", everyone, short, "urchin"),
		sc("bwtag", everyone, short, "bwtags"), sc("tagdescription", everyone, short),
	),
	"mcsr": mod(optIn,
		sc("elo", everyone, stats, "mcsr", "ranked"), sc("session", everyone, stats, "mcsrsession"),
		sc("lastmatch", everyone, stats, "rankedmatch"), sc("record", everyone, stats, "matchrecord"),
		sc("lb", everyone, stats, "rankedlb", "mcsrlb"), sc("race", everyone, stats, "weeklyrace"),
		sc("pb", everyone, stats, "personalbest"), sc("pace", everyone, stats, "pacesession", "splits"),
		sc("nethers", everyone, stats, "nph"), sc("lastfort", everyone, stats, "lastpace", "previousfort"),
	).protectReplay(),
	"fortnite": mod(optIn,
		sc("fn", everyone, stats), sc("fnstats", everyone, stats, "fortnitestats"), sc("fnseason", everyone, stats),
		sc("fnsession", everyone, stats), sc("fnstore", everyone, stats, "itemshop", "fnshop"),
	).protectReplay(),
	"codm": mod(optIn, sc("codm", everyone, stats, "codmprofile", "codmrank")),
	"clashroyale": mod(optIn,
		sc("cr", everyone, stats), sc("crstats", everyone, stats, "clashroyale"), sc("crdecks", everyone, stats, "crdeck"),
		sc("crranked", everyone, stats, "crpol"), sc("crroad", everyone, stats, "crtrophy"),
	),
	"valorant": mod(optIn,
		sc("val", everyone, stats), sc("valrank", everyone, stats), sc("valrecord", everyone, stats),
		sc("valmatches", everyone, stats, "valhistory"), sc("valaccount", everyone, stats, "valwho"),
		sc("vallb", everyone, stats, "valleaderboard"), sc("valshop", everyone, stats, "valrotation"),
	),
	"giveaway": mod(optIn, sc("giveaway", everyone, noDelay), sc("reroll", mods, noDelay)),
	"raffle": mod(optIn,
		sc("raffle", everyone, noDelay), sc("sraffle", everyone, noDelay, "singleraffle"), sc("mraffle", everyone, noDelay, "multiraffle"),
		sc("cancelraffle", everyone, noDelay),
	),
	"draw": mod(core,
		sc("join", everyone, noDelay).yields(), sc("enter", everyone, noDelay, "ticket").yields(),
		sc("check", everyone, noDelay).yields().userCooldown(stats), sc("claim", everyone, noDelay).yields(),
		sc("winner", everyone, short).yields(),
	),
	"queue": mod(optIn,
		sc("queue", everyone, noDelay), sc("join", everyone, noDelay), sc("leave", everyone, noDelay),
		sc("pos", everyone, noDelay, "position").userCooldown(short), sc("list", everyone, short, "queuelist"),
	).protectReplay(),
	"quotes": mod(optIn, sc("quote", everyone, noDelay, "quotes"), sc("quoteadd", everyone, noDelay, "addquote")),
	"loyalty": mod(optIn,
		sc("points", everyone, short), sc("setpoints", mods, noDelay), sc("watchtime", everyone, short), sc("leaderboard", everyone, stats, "top"),
		sc("freeze", mods, noDelay), sc("unfreeze", mods, noDelay),
	),
	"gamble": mod(optIn, sc("gamble", everyone, noDelay)),
	"duel":   mod(optIn, sc("duel", everyone, noDelay)),
	"time":   mod(optIn, sc("time", everyone, lookup)),
	"songqueue": mod(optIn,
		sc("sr", everyone, short, "songrequest", "songreq"), sc("song", everyone, short, "current", "nowplaying", "np"),
		sc("skip", mods, noDelay, "next"), sc("clear", mods, noDelay), sc("remove", everyone, noDelay), sc("srlist", everyone, short, "songlist"),
	).protectReplay(),
	"trial": mod(core,
		sc("ign", everyone, noDelay), sc("event", everyone, noDelay), sc("drop", everyone, noDelay, "drops"),
		sc("cape", everyone, noDelay), sc("socials", everyone, noDelay), sc("twitter", everyone, noDelay, "x"),
		sc("youtube", everyone, noDelay, "yt"), sc("tiktok", everyone, noDelay), sc("instagram", everyone, noDelay, "ig"),
		sc("schedule", everyone, noDelay), sc("merch", everyone, noDelay), sc("sens", everyone, noDelay, "settings", "crosshair"),
		sc("specs", everyone, noDelay, "setup", "pc"), sc("prime", everyone, noDelay, "sub"), sc("lurk", everyone, noDelay), sc("unlurk", everyone, noDelay),
	).trialOrigin(),
}

func shippedOf(m catalog.RuntimeModule) shippedModule {
	out := shippedModule{kind: m.Kind, beta: m.Beta, alpha: m.Alpha, trial: m.Trial, replay: m.ProtectReplay}
	for _, c := range m.Commands {
		out.commands = append(out.commands, shippedCommand{
			name: c.Name, perm: c.Perm, cooldown: c.Cooldown, user: c.UserCooldown,
			live: c.LiveOnly, yield: c.Yield, numeric: c.NumericSuffix, aliases: c.Aliases,
		})
	}
	return out
}

func TestShippedCommandContract(t *testing.T) {
	got := make(map[string]shippedModule)
	for _, m := range catalog.RuntimeModules() {
		got[m.Key] = shippedOf(m)
	}
	assert.Equal(t, shippedContract, got)
}

var noGoModule = map[string]string{
	catalog.ModCounters: "a catalog tool: counters are rows on the loyalty service and the tile is not toggleable",
	catalog.ModStream:   "stream-editor commands live on the streameditors core module and the tile is not toggleable",
}

const notInDashboard = "moderation"

func runtimeNames() (named, core map[string]bool) {
	named, core = map[string]bool{}, map[string]bool{}
	for _, m := range catalog.RuntimeModules() {
		switch {
		case m.Name == "":
		case m.Kind == catalog.RuntimeCore:
			core[m.Name] = true
		default:
			named[m.Name] = true
		}
	}
	return named, core
}

func runtimeModuleKeys() map[string]bool {
	named, core := runtimeNames()
	keys := map[string]bool{}
	for k := range named {
		keys[k] = true
	}
	for k := range core {
		keys[k] = true
	}
	return keys
}

func TestModIDsAreModuleViewKeysSesameReads(t *testing.T) {
	keys := runtimeModuleKeys()
	for _, spec := range modulevars.Catalog() {
		keys[spec.ID] = true
	}
	for _, id := range modIDs {
		_, exempt := noGoModule[id]
		assert.True(t, keys[id] || exempt, id)
	}
}

func TestEveryNamedSesameModuleHasAModID(t *testing.T) {
	named, _ := runtimeNames()
	for name := range named {
		assert.True(t, slices.Contains(modIDs, name) || name == notInDashboard, name)
	}
}

func TestExemptionsDoNotOutliveTheirReason(t *testing.T) {
	keys := runtimeModuleKeys()
	for id := range noGoModule {
		assert.False(t, keys[id], id)
	}
	assert.False(t, slices.Contains(modIDs, notInDashboard))
}

func moduleTriggers(m catalog.RuntimeModule) []string {
	var out []string
	for _, c := range m.Commands {
		out = append(out, c.Name)
		out = append(out, c.Aliases...)
	}
	return out
}

func raffleTriggers(drawTriggers []string) []string {
	return slices.DeleteFunc(slices.Clone(drawTriggers), func(trigger string) bool { return trigger == "check" || trigger == "claim" })
}

func goTriggers() map[string][]string {
	out := map[string][]string{}
	for _, m := range catalog.RuntimeModules() {
		out[m.Name] = moduleTriggers(m)
	}
	delete(out, "")
	out[catalog.ModGiveaway] = slices.Concat(out[catalog.ModGiveaway], out["draw"])
	out[catalog.ModRaffle] = slices.Concat(out[catalog.ModRaffle], raffleTriggers(out["draw"]))
	return out
}

func toggleableIDs() map[string]bool {
	named, _ := runtimeNames()
	ids := map[string]bool{}
	for _, def := range catalog.Modules() {
		ids[def.ID] = def.Toggleable()
	}
	for name := range named {
		ids[name] = name != notInDashboard
	}
	maps.DeleteFunc(ids, func(_ string, on bool) bool { return !on })
	return ids
}

func TestToggleableCatalogTriggersMatchEveryRegisteredGoCommand(t *testing.T) {
	triggers := goTriggers()
	ids := toggleableIDs()
	for id := range ids {
		def, ok := catalog.Module(id)
		assert.True(t, ok, id)
		var allowed []string
		for name := range def.AllowedTriggers() {
			allowed = append(allowed, name)
		}
		assert.Equal(t, slices.Sorted(slices.Values(triggers[id])), slices.Sorted(slices.Values(allowed)), id)
	}
}
