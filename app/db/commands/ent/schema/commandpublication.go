// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type CommandPublication struct{ ent.Schema }

func (CommandPublication) Fields() []ent.Field {
	return []ent.Field{
		field.Bytes("payload").Immutable(),
		field.Int64("lease_until").Default(0),
	}
}

func (CommandPublication) Indexes() []ent.Index {
	return []ent.Index{index.Fields("lease_until", "id")}
}
