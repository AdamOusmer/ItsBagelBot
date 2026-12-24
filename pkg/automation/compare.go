// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"cmp"

	domain "ItsBagelBot/internal/domain/automation"
)

func CompareOrdered[T cmp.Ordered](op string, a, b T) bool {
	return domain.CompareOp(op).Holds(cmp.Compare(a, b))
}
