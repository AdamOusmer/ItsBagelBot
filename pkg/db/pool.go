// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"math/rand/v2"
	"time"

	"ItsBagelBot/pkg/env"

	"github.com/go-sql-driver/mysql"
)

func openPool(mc *mysql.Config, cfg Config) (*sql.DB, error) {

	maxConns := resolveMaxConns(cfg.MaxConns)

	connector, err := newInstrumentedConnector(mc)
	if err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(context.Background())
	pool := sql.OpenDB(poolConnector{Connector: connector, stop: stop})

	pool.SetMaxOpenConns(maxConns)
	pool.SetMaxIdleConns(maxConns)
	pool.SetConnMaxLifetime(jitteredConnMaxLifetime())
	pool.SetConnMaxIdleTime(connMaxIdleTime)

	startKeepAlive(ctx, pool)

	startPoolStats(ctx, pool, cfg.Monitor)

	return pool, nil
}

type poolConnector struct {
	driver.Connector
	stop context.CancelFunc
}

func (c poolConnector) Close() error {
	c.stop()
	if inner, ok := c.Connector.(io.Closer); ok {
		return inner.Close()
	}
	return nil
}

func jitteredConnMaxLifetime() time.Duration {
	return connMaxLifetime + rand.N(connMaxLifetimeJitter)
}

func resolveMaxConns(maxConns int) int {
	if maxConns <= 0 {
		maxConns = env.GetInt("DB_MAX_OPEN_CONNS", defaultMaxConns)
	}
	if maxConns <= 0 {
		maxConns = defaultMaxConns
	}
	return maxConns
}
