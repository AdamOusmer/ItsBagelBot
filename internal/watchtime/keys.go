// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package watchtime

import "strconv"

const (
	TickKeyPrefix      = "loyaltick:"
	TickClaimKeyPrefix = TickKeyPrefix + "claim:"
	ScheduleKeyPrefix  = TickKeyPrefix + "state:"

	DueKey = TickKeyPrefix + "due"
)

func TickKey(id uint64) string { return TickKeyPrefix + strconv.FormatUint(id, 10) }

func TickClaimKey(id uint64) string { return TickClaimKeyPrefix + strconv.FormatUint(id, 10) }

func ScheduleKey(id uint64) string { return ScheduleKeyPrefix + strconv.FormatUint(id, 10) }
