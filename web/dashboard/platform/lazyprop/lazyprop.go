// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package lazyprop

import (
	"context"

	"go.laravel.com/inertia"
)

func Pick[D, T any](source func() D, pick func(D) T) *inertia.Prop {
	return inertia.Lazy(func(context.Context) (T, error) { return pick(source()), nil })
}
