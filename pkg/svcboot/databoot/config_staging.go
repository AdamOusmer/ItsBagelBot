// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

//go:build staging

package databoot

import (
	"ItsBagelBot/pkg/db"
	"ItsBagelBot/pkg/svcboot"
)

const databaseCheck = "sqlite"

func databaseConfig(core svcboot.Core) db.Config {
	return db.Config{Schema: core.Service}
}

func migrationsEnabled() bool { return true }
