// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import (
	"slices"
	"strings"
)

const (
	ModChannelpoints = "channelpoints"
	ModTimers        = "timers"
	ModAutomations   = "automations"
	ModLoyalty       = "loyalty"
	ModCounters      = "counters"
	ModGamble        = "gamble"
	ModDuel          = "duel"
	ModTriggers      = "triggers"
	ModTime          = "time"
	ModEmoteplay     = "emoteplay"
	ModPersonality   = "personality"
	ModAutomod       = "automod"
	ModShoutout      = "shoutout"
	ModAlerts        = "alerts"
	ModUrchin        = "urchin"
	ModMcsr          = "mcsr"
	ModFortnite      = "fortnite"
	ModCodm          = "codm"
	ModClashroyale   = "clashroyale"
	ModValorant      = "valorant"
	ModQueue         = "queue"
	ModRaffle        = "raffle"
	ModQuotes        = "quotes"
	ModGovee         = "govee"
	ModGiveaway      = "giveaway"
	ModSongqueue     = "songqueue"
	ModStream        = "stream"
	ModCmd           = "cmd"
)

var moduleCatalog = func() []ModuleDef {
	defs := []ModuleDef{
		channelpointsModule,
		streamModule,
		cmdModule,
		timersModule,
		automationsModule,
		loyaltyModule,
		countersModule,
	}
	defs = append(defs, gameModules...)
	defs = append(defs,
		triggersModule,
		timeModule,
		emoteplayModule,
		personalityModule,
		automodModule,
		shoutoutModule,
		alertsModule,
		urchinModule,
		mcsrModule,
		fortniteModule,
		codmModule,
		clashroyaleModule,
		valorantModule,
		queueModule,
		giveawayModule,
		raffleModule,
		quotesModule,
		goveeModule,
		songqueueModule,
	)
	out := make([]ModuleDef, len(defs))
	for i, def := range defs {
		out[i] = withRuntimeFacts(namespacedModuleDef(def))
	}
	return out
}()

func Modules() []ModuleDef { return slices.Clone(moduleCatalog) }

func Module(id string) (ModuleDef, bool) {
	i := slices.IndexFunc(moduleCatalog, func(d ModuleDef) bool { return d.ID == id })
	if i < 0 {
		return ModuleDef{}, false
	}
	return moduleCatalog[i], true
}

func Children(parentID string) []ModuleDef {
	var out []ModuleDef
	for _, def := range moduleCatalog {
		if def.Parent == parentID {
			out = append(out, def)
		}
	}
	return out
}

func BetaModuleAt(pathname string) (ModuleDef, bool) {
	i := slices.IndexFunc(moduleCatalog, func(d ModuleDef) bool {
		return d.Beta && d.Href != "" && (pathname == d.Href || strings.HasPrefix(pathname, d.Href+"/"))
	})
	if i < 0 {
		return ModuleDef{}, false
	}
	return moduleCatalog[i], true
}

var categoryOrder = []string{"Moderation", "Chat", "Channel", "Points", "Play", "Gear", "Stats"}

func CategoryOrder() []string { return slices.Clone(categoryOrder) }

func (d ModuleDef) Link() string {
	if d.Href != "" {
		return d.Href
	}
	return "/modules/" + d.ID
}
