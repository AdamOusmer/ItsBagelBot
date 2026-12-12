// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package entutil

import (
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
)

func ForUpdate(s *sql.Selector) {
	if s.Dialect() != dialect.SQLite {
		s.ForUpdate()
	}
}
