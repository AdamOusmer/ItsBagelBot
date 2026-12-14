// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db

import (
	"context"
	"database/sql"
)

type TxWithOptions[T Tx] struct {
	Begin   func(context.Context, *sql.TxOptions) (T, error)
	Options *sql.TxOptions
}

func (s TxWithOptions[T]) Tx(ctx context.Context) (T, error) {
	return s.Begin(ctx, s.Options)
}

func ReadCommittedTx(dialect string) *sql.TxOptions {
	if dialect == "mysql" {
		return &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	}
	return nil
}
