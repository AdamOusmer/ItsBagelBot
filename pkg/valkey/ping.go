// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package valkey

import (
	"context"

	valkey_go "github.com/valkey-io/valkey-go"
)

func Ping(ctx context.Context, client valkey_go.Client) error {
	return client.Do(ctx, client.B().Ping().Build()).Error()
}
