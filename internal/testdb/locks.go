// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package testdb

import (
	"context"
	"database/sql"
	"errors"
	"sync/atomic"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-sql-driver/mysql"
)

type ObservedDriver struct {
	*entsql.Driver
	Deadlocks atomic.Int64
	Timeouts  atomic.Int64
}

func Observe(pool *sql.DB) *ObservedDriver {
	return &ObservedDriver{Driver: entsql.OpenDB(dialect.MySQL, pool)}
}

func (d *ObservedDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	return d.BeginTx(ctx, nil)
}

func (d *ObservedDriver) BeginTx(ctx context.Context, opts *sql.TxOptions) (dialect.Tx, error) {
	tx, err := d.Driver.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &observedTx{Tx: tx, owner: d}, nil
}

type observedTx struct {
	dialect.Tx
	owner *ObservedDriver
}

func (t *observedTx) observe(err error) error {
	var conflict *mysql.MySQLError
	if !errors.As(err, &conflict) {
		return err
	}
	switch conflict.Number {
	case 1213:
		t.owner.Deadlocks.Add(1)
	case 1205:
		t.owner.Timeouts.Add(1)
	}
	return err
}

func (t *observedTx) Query(ctx context.Context, q string, args, result any) error {
	return t.observe(t.Tx.Query(ctx, q, args, result))
}

func (t *observedTx) Exec(ctx context.Context, q string, args, result any) error {
	return t.observe(t.Tx.Exec(ctx, q, args, result))
}
