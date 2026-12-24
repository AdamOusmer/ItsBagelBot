// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package catalog

import (
	"time"

	drawrpc "ItsBagelBot/internal/domain/rpc/draw"
	loyaltyrpc "ItsBagelBot/internal/domain/rpc/loyalty"
	modulesrpc "ItsBagelBot/internal/domain/rpc/modules"
)

const FreezeMaxMinutes = int(loyaltyrpc.FreezeMaximum / time.Minute)

type giveawayLimitSet struct {
	MaxPoints                 int64
	MaxWatchHours             int64
	MaxFollowDays             int
	MaxAccountDays            int
	MaxSkipDays               int
	LuckMin                   int
	LuckMax                   int
	RefusalEnabled            bool
	MaxWinners                int
	RaffleMaxPrize            int64
	RaffleDefaultPrize        int64
	RaffleMinSeconds          int
	RaffleDefaultSeconds      int
	SplitRaffleDefaultWinners int
	RaffleBareMode            string
	RaffleMidCountEnabled     bool
	GiveawayDefaultWinners    int
	GiveawayEntryWindow       int
	GiveawayMinEntryWindow    int
	GiveawayMaxPresets        int
	GiveawayPresetNameMax     int
	GiveawayPrizeMaxLen       int
	ClaimWindowMin            int
	ClaimWindowMax            int
	ClaimWindowDefault        int
	MaxOpen                   int
	GiveawayRoundIDMaxLen     int
	GiveawayMaxRecentPage     int
}

func GiveawayLimits() giveawayLimitSet { return giveawayLimits }

var giveawayLimits = giveawayLimitSet{
	MaxPoints:                 1_000_000_000,
	MaxWatchHours:             10_000,
	MaxFollowDays:             3650,
	MaxAccountDays:            3650,
	MaxSkipDays:               90,
	LuckMin:                   100,
	LuckMax:                   300,
	RefusalEnabled:            true,
	MaxWinners:                drawrpc.MaxWinners,
	RaffleMaxPrize:            1_000_000,
	RaffleDefaultPrize:        1000,
	RaffleMinSeconds:          5,
	RaffleDefaultSeconds:      60,
	SplitRaffleDefaultWinners: 3,
	RaffleBareMode:            "single",
	RaffleMidCountEnabled:     true,
	GiveawayDefaultWinners:    1,
	GiveawayEntryWindow:       180,
	GiveawayMinEntryWindow:    1,
	GiveawayMaxPresets:        10,
	GiveawayPresetNameMax:     24,
	GiveawayPrizeMaxLen:       modulesrpc.GiveawayPrizeMaxLen,
	ClaimWindowMin:            30,
	ClaimWindowMax:            900,
	ClaimWindowDefault:        120,
	MaxOpen:                   7200,
	GiveawayRoundIDMaxLen:     modulesrpc.GiveawayRoundIDMaxLen,
	GiveawayMaxRecentPage:     modulesrpc.GiveawayMaxRecentPage,
}

type GiveawayRuleNumber struct {
	Key string
	Max int64
}

func GiveawayRuleNumbers() []GiveawayRuleNumber {
	l := giveawayLimits
	return []GiveawayRuleNumber{
		{"min_points", l.MaxPoints},
		{"min_watch_seconds", l.MaxWatchHours * 3600},
		{"min_follow_days", int64(l.MaxFollowDays)},
		{"min_account_days", int64(l.MaxAccountDays)},
		{"skip_winners_days", int64(l.MaxSkipDays)},
		{"sub_luck_percent", int64(l.LuckMax)},
	}
}

func GiveawayRuleToggles() []string { return []string{"exclude_mods", "followers_only"} }
