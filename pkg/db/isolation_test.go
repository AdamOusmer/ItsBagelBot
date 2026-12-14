// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db_test

import (
	"context"
	"database/sql"
	"testing"

	"ItsBagelBot/pkg/db"
	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadCommittedTx(t *testing.T) {
	for _, tc := range []struct {
		dialect string
		want    *sql.TxOptions
	}{
		{"mysql", &sql.TxOptions{Isolation: sql.LevelReadCommitted}},
		{"sqlite3", nil},
	} {
		t.Run(tc.dialect, func(t *testing.T) {
			assert.Equal(t, tc.want, db.ReadCommittedTx(tc.dialect))
		})
	}
}

func TestTransactionOptionsSurviveLockRetry(t *testing.T) {
	for _, opts := range []*sql.TxOptions{nil, db.ReadCommittedTx("mysql"), {Isolation: sql.LevelRepeatableRead, ReadOnly: true}} {
		owner := &transactionStarter{}
		var seen []*sql.TxOptions
		starter := db.TxWithOptions[*transactionAttempt]{
			Options: opts,
			Begin: func(ctx context.Context, actual *sql.TxOptions) (*transactionAttempt, error) {
				seen = append(seen, actual)
				return owner.Tx(ctx)
			},
		}
		err := db.RetryWithTx(t.Context(), starter, func(tx *transactionAttempt) error {
			if tx.owner.counts.starts == 1 {
				return &mysql.MySQLError{Number: db.MySQLDeadlock}
			}
			return nil
		})
		require.NoError(t, err)
		require.Equal(t, []*sql.TxOptions{opts, opts}, seen)
		require.Equal(t, transactionCounts{starts: 2, commits: 1, rollbacks: 1}, owner.counts)
	}
}
