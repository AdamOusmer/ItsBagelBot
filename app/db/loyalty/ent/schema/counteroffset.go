// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type CounterOffset struct {
	ent.Schema
}

func (CounterOffset) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("subject").MaxLen(128).Immutable(),
		field.Uint64("last_seq"),
		field.Int64("updated_at"),
	}
}

func (CounterOffset) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_counter_offsets"}}
}
