// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package engine

import "time"

const (
	gambleDefaultMinBet     = int64(1)
	gambleDefaultMaxBet     = int64(1000)
	gambleDefaultWinPercent = int64(50)
	gambleMinWinPercent     = int64(1)
	gambleMaxWinPercent     = int64(100)
	gambleDefaultCooldown   = int64(10)
	gambleMaxCooldown       = int64(600)
)

type GambleSettings struct {
	MinBet          int64
	MaxBet          int64
	WinPercent      int64
	CooldownSeconds int64
}

func ClampGambleSettings(minBet, maxBet, winPercent, cooldownSeconds int64) GambleSettings {
	s := GambleSettings{
		MinBet:          gambleDefaultMinBet,
		MaxBet:          gambleDefaultMaxBet,
		WinPercent:      gambleDefaultWinPercent,
		CooldownSeconds: gambleDefaultCooldown,
	}
	if minBet > 0 {
		s.MinBet = minBet
	}
	if maxBet > 0 {
		s.MaxBet = maxBet
	}
	s.MaxBet = max(s.MaxBet, s.MinBet)
	if winPercent > 0 {
		s.WinPercent = min(max(winPercent, gambleMinWinPercent), gambleMaxWinPercent)
	}
	if cooldownSeconds > 0 {
		s.CooldownSeconds = min(cooldownSeconds, gambleMaxCooldown)
	}
	return s
}

func (d Deps) RollGamble() (int64, error) {
	if d.GambleRoll != nil {
		return d.GambleRoll()
	}
	n, err := cryptoInt(100)
	if err != nil {
		return 0, err
	}
	return n + 1, nil
}

func GambleWins(roll, winPercent int64) bool { return roll <= winPercent }

func GambleCooldown(secs int64) time.Duration { return time.Duration(secs) * time.Second }
