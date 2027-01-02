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

var limits = catalog.GiveawayLimits()

var Limits = RuleLimits{
	MaxPoints:      limits.MaxPoints,
	MaxWatchHours:  uint64(limits.MaxWatchHours),
	MaxFollowDays:  limits.MaxFollowDays,
	MaxAccountDays: limits.MaxAccountDays,
	MaxSkipDays:    limits.MaxSkipDays,
	LuckMin:        limits.LuckMin,
	LuckMax:        limits.LuckMax,
	CheckCooldown:  catalog.DrawCheckCooldown,
	RefusalEnabled: limits.RefusalEnabled,
}
