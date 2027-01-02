// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package perm

import "slices"

type Level string

const (
	Everyone    Level = "everyone"
	Sub         Level = "sub"
	VIP         Level = "vip"
	Mod         Level = "mod"
	LeadMod     Level = "lead_mod"
	Broadcaster Level = "broadcaster"
)

var ladder = [...]Level{Everyone, Sub, VIP, Mod, LeadMod, Broadcaster}

func Levels() []Level { return slices.Clone(ladder[:]) }

func Names() []string {
	out := make([]string, len(ladder))
	for i, level := range ladder {
		out[i] = string(level)
	}
	return out
}

func Parse(raw string) (Level, bool) {
	level := Level(raw)
	return level, level.Rank() >= 0
}

// Rank is -1 for a value outside the ladder; treat that as no access, never as Everyone.
func (l Level) Rank() int { return slices.Index(ladder[:], l) }
