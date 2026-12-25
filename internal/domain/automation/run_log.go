// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import "strconv"

func RunLogKey(channel uint64) string {
	return "automation:runs:{" + strconv.FormatUint(channel, 10) + "}"
}
