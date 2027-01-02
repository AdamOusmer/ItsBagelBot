// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package core

import "time"

const lateOffline = 3 * time.Minute

func SessionJustStarted(atUnix int64) bool {
	return time.Since(time.Unix(atUnix, 0)) < lateOffline
}
