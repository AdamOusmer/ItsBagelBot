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

var limits = catalog.GiveawayLimits()

var Pins = PolicyPins{
	EntryWeight: 100, MaxWinners: limits.MaxWinners, GiveawayDefaultWinners: limits.GiveawayDefaultWinners, RaffleDefaultWinners: 1,
	GiveawayEntryWindow: limitSeconds(limits.GiveawayEntryWindow), GiveawayMinEntryWindow: limitSeconds(limits.GiveawayMinEntryWindow), GiveawayMaxEntryWindow: 2 * time.Hour,
	GiveawayMaxPresets: limits.GiveawayMaxPresets, GiveawayPresetNameMax: limits.GiveawayPresetNameMax,
	MultiRaffleDefaultWinners: limits.SplitRaffleDefaultWinners, AutoDivisor: 10,
	ClaimWindowMin: limitSeconds(limits.ClaimWindowMin), ClaimWindowMax: limitSeconds(limits.ClaimWindowMax), ClaimWindowDefault: limitSeconds(limits.ClaimWindowDefault),
	PayoutHorizon: 24 * time.Hour, VerifyingNotice: 10 * time.Second, VerifyStuck: 2 * time.Minute,
	ModActionTimeout: 30 * time.Minute, GiveawayHorizon: 24 * time.Hour, RemindInterval: 5 * time.Minute, RefusalInterval: 10 * time.Second, MidCountDefault: limits.RaffleMidCountEnabled,
	MaxOpen: limitSeconds(limits.MaxOpen), WinnerCooldown: catalog.DrawWinnerCooldown, GiveawayStatusCooldown: 5 * time.Second,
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
