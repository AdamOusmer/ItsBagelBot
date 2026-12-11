// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing

import (
	"slices"

	"ItsBagelBot/web/dashboard/services"
)

var pendingPrizeStates = []string{"selected", "preparing", "needs_review", "scheduled", "active"}

func hasPendingPrize(prizes []services.PrizeAward) bool {
	return slices.ContainsFunc(prizes, func(prize services.PrizeAward) bool { return slices.Contains(pendingPrizeStates, prize.State) })
}
