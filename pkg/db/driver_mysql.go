// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package db

import (
	"ItsBagelBot/pkg/env"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

func NewDriver(cfg Config) (*entsql.Driver, error) {

	mc := newMySQLConfig(cfg)

	tlsName, err := registerTLS([]byte(env.Get("DB_CA_CERT", "")), cfg.Address)
	if err != nil {
		return nil, err
	}
	mc.TLSConfig = tlsName

	pool, err := openPool(mc, cfg)
	if err != nil {
		return nil, err
	}

	return entsql.OpenDB(dialect.MySQL, pool), nil
}
