// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package gate

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/rate"
)

var importRate = rate.Per(10, time.Minute)

func ImportLimited(ctx context.Context, userID string) bool {
	_, err := rate.Attempt(ctx, "import:"+userID, importRate)
	var limited *rate.TooManyAttemptsError
	return errors.As(err, &limited)
}
