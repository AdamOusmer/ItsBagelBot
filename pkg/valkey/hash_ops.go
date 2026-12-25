// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"

	valkey_go "github.com/valkey-io/valkey-go"
)

// ReadHashInt tells a missing field from a failed read.
func ReadHashInt(ctx context.Context, client valkey_go.Client, key, field string) (int64, bool, error) {
	v, err := client.Do(ctx, client.B().Hget().Key(key).Field(field).Build()).AsInt64()
	if valkey_go.IsValkeyNil(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return v, true, nil
}
