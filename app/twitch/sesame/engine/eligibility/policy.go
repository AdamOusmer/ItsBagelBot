// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package eligibility

import (
	"time"

	"ItsBagelBot/pkg/catalog"
)

type RuleLimits struct {
	MaxPoints      int64
	MaxWatchHours  uint64
	MaxFollowDays  int
	MaxAccountDays int
	MaxSkipDays    int
	LuckMin        int
	LuckMax        int
	CheckCooldown  time.Duration
	RefusalEnabled bool
}

var Limits = RuleLimits{
	MaxPoints:      catalog.GiveawayLimits.MaxPoints,
	MaxWatchHours:  uint64(catalog.GiveawayLimits.MaxWatchHours),
	MaxFollowDays:  catalog.GiveawayLimits.MaxFollowDays,
	MaxAccountDays: catalog.GiveawayLimits.MaxAccountDays,
	MaxSkipDays:    catalog.GiveawayLimits.MaxSkipDays,
	LuckMin:        catalog.GiveawayLimits.LuckMin,
	LuckMax:        catalog.GiveawayLimits.LuckMax,
	CheckCooldown:  catalog.DrawCheckCooldown,
	RefusalEnabled: catalog.GiveawayLimits.RefusalEnabled,
}
