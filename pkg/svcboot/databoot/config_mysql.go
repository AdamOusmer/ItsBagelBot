// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build !staging

package databoot

import (
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/env"
	"ItsBagelBot/pkg/svcboot"
)

const databaseCheck = "mysql"

func databaseConfig(core svcboot.Core) db.Config {
	return db.Config{
		Address:  env.Get("DB_ADDR", "127.0.0.1:3306"),
		Username: env.MustGet("DB_USER"),
		Password: env.MustGet("DB_PASS"),
		Schema:   env.MustGet("DB_SCHEMA"),
		Monitor:  core.NR,
	}
}

func migrationsEnabled() bool { return env.GetBool("DB_AUTO_MIGRATE", true) }
