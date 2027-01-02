// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type CommandMove struct{ ent.Schema }

func (CommandMove) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("user_id").Unique().Immutable(),
		field.Int("command_id").Unique().Immutable(),
		field.Int64("lease_until").Default(0),
		field.Int("revision").Immutable(),
		field.Bool("active").Immutable(),
		field.Bytes("payload").Immutable().MaxLen(16777215),
	}
}

func (CommandMove) Indexes() []ent.Index { return []ent.Index{index.Fields("lease_until", "id")} }
