// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type CommandCursor struct{ ent.Schema }

func (CommandCursor) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").Immutable(),
		field.Int("position"),
		field.Int64("retired_through").Default(0),
		field.Bytes("outcome").MaxLen(16777215),
	}
}
