// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type AccountFence struct {
	ent.Schema
}

func (AccountFence) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").
			StorageKey("user_id").
			SchemaType(map[string]string{dialect.MySQL: "bigint"}).
			Annotations(entsql.Annotation{Incremental: new(false)}).
			Immutable(),
		field.Int64("account_created_at"),
		field.Int32("deleted").Default(0),
	}
}

func (AccountFence) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_account_fences"}}
}
