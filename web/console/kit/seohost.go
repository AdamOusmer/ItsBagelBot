// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"strings"

	"ItsBagelBot/internal/domain/i18n"
)

type SeoHost string

const (
	SeoDashboard   SeoHost = "dashboard"
	SeoStats       SeoHost = "stats"
	SeoLeaderboard SeoHost = "leaderboard"
	SeoCommands    SeoHost = "commands"
	SeoQueue       SeoHost = "queue"
)

var SeoOrigin = map[SeoHost]string{
	SeoDashboard:   i18n.DashboardURL,
	SeoStats:       "https://stats.itsbagelbot.com",
	SeoLeaderboard: "https://leaderboard.itsbagelbot.com",
	SeoCommands:    "https://commands.itsbagelbot.com",
	SeoQueue:       "https://queue.itsbagelbot.com",
}

func SeoHostOf(hostname string) SeoHost {
	label, _, _ := strings.Cut(hostname, ".")
	switch host := SeoHost(label); host {
	case SeoStats, SeoLeaderboard, SeoCommands, SeoQueue:
		return host
	}
	return SeoDashboard
}
