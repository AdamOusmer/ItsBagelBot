// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package overview

import (
	"time"

	"ItsBagelBot/web/laravel-admin/services"
)

type enrollmentDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

func emptyStats() map[string]int {
	return map[string]int{
		"total_users":   0,
		"active_users":  0,
		"premium_users": 0,
		"vip_users":     0,
		"paid_users":    0,
		"granted_users": 0,
	}
}

func emptyEnrollment(days int, now time.Time) map[string]any {
	count := max(1, days)
	series := make([]enrollmentDay, count)
	for i := range series {
		day := now.UTC().AddDate(0, 0, i+1-count)
		series[i] = enrollmentDay{Date: day.Format(time.DateOnly)}
	}
	return map[string]any{"days": series, "stats": emptyStats()}
}

func emptyTrials() map[string]any {
	return map[string]any{"version": 1, "trials": []any{}}
}

func emptyFeed() services.FeedBoard {
	return services.FeedBoard{Total: "0", Ranked: "0", Entries: []services.FeedBoardEntry{}}
}
