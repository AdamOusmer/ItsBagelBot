// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package streamelements

import "math"

const maxWhole = 1 << 31

func wholeInt(f float64) int {
	return int(math.Max(-maxWhole, math.Min(maxWhole, f)))
}
