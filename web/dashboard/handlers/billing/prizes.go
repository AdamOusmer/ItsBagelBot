// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package billing

import (
	"slices"

	giveawaysrpc "ItsBagelBot/internal/domain/rpc/giveaways"

	"ItsBagelBot/web/dashboard/services"
)

func hasUndeliveredPrize(prizes []services.PrizeAward) bool {
	undelivered := giveawaysrpc.UndeliveredAwardStates()
	return slices.ContainsFunc(prizes, func(prize services.PrizeAward) bool { return slices.Contains(undelivered, prize.State) })
}
