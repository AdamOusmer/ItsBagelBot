// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package draw

import (
	"math"
	"time"

	"ItsBagelBot/pkg/catalog"
)

type PolicyPins struct {
	EntryWeight               int64
	MaxWinners                int
	GiveawayDefaultWinners    int
	GiveawayEntryWindow       time.Duration
	GiveawayMinEntryWindow    time.Duration
	GiveawayMaxEntryWindow    time.Duration
	GiveawayMaxPresets        int
	GiveawayPresetNameMax     int
	RaffleDefaultWinners      int
	MultiRaffleDefaultWinners int
	AutoDivisor               int
	ClaimWindowMin            time.Duration
	ClaimWindowMax            time.Duration
	ClaimWindowDefault        time.Duration
	PayoutHorizon             time.Duration
	VerifyingNotice           time.Duration
	VerifyStuck               time.Duration
	ModActionTimeout          time.Duration
	GiveawayHorizon           time.Duration
	RemindInterval            time.Duration
	RefusalInterval           time.Duration
	MidCountDefault           bool
	MaxOpen                   time.Duration
	WinnerCooldown            time.Duration
	GiveawayStatusCooldown    time.Duration
}

func limitSeconds(n int) time.Duration { return time.Duration(n) * time.Second }

var Pins = PolicyPins{
	EntryWeight: 100, MaxWinners: catalog.GiveawayLimits.MaxWinners, GiveawayDefaultWinners: catalog.GiveawayLimits.GiveawayDefaultWinners, RaffleDefaultWinners: 1,
	GiveawayEntryWindow: limitSeconds(catalog.GiveawayLimits.GiveawayEntryWindow), GiveawayMinEntryWindow: limitSeconds(catalog.GiveawayLimits.GiveawayMinEntryWindow), GiveawayMaxEntryWindow: 2 * time.Hour,
	GiveawayMaxPresets: catalog.GiveawayLimits.GiveawayMaxPresets, GiveawayPresetNameMax: catalog.GiveawayLimits.GiveawayPresetNameMax,
	MultiRaffleDefaultWinners: catalog.GiveawayLimits.SplitRaffleDefaultWinners, AutoDivisor: 10,
	ClaimWindowMin: limitSeconds(catalog.GiveawayLimits.ClaimWindowMin), ClaimWindowMax: limitSeconds(catalog.GiveawayLimits.ClaimWindowMax), ClaimWindowDefault: limitSeconds(catalog.GiveawayLimits.ClaimWindowDefault),
	PayoutHorizon: 24 * time.Hour, VerifyingNotice: 10 * time.Second, VerifyStuck: 2 * time.Minute,
	ModActionTimeout: 30 * time.Minute, GiveawayHorizon: 24 * time.Hour, RemindInterval: 5 * time.Minute, RefusalInterval: 10 * time.Second, MidCountDefault: catalog.GiveawayLimits.RaffleMidCountEnabled,
	MaxOpen: limitSeconds(catalog.GiveawayLimits.MaxOpen), WinnerCooldown: catalog.DrawWinnerCooldown, GiveawayStatusCooldown: 5 * time.Second,
}

func ResolveWinners(p WinnerPolicy, entrants int, prize Prize) int {
	count := p.Count
	if p.Auto && entrants > 0 {
		count = (entrants-1)/Pins.AutoDivisor + 1
	}
	count = min(count, Pins.MaxWinners)
	if p := prize.Points; p > 0 && p <= math.MaxInt32 {
		count = min(count, int(p))
	}
	return max(1, count)
}
