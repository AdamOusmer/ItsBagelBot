// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package module

import "ItsBagelBot/internal/domain/event/lane"

type Regress int

const (
	RegressStandard Regress = iota
	RegressPremium
	RegressStream
)

func (r Regress) String() string {
	switch r {
	case RegressPremium:
		return string(lane.Premium)
	case RegressStream:
		return string(lane.Stream)
	default:
		return string(lane.Standard)
	}
}

func RegressFromLane(name lane.Name) Regress {
	switch name {
	case lane.Premium:
		return RegressPremium
	case lane.Stream:
		return RegressStream
	default:
		return RegressStandard
	}
}

func (r Regress) IsPremium() bool { return r == RegressPremium }
