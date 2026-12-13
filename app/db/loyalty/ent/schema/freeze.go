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

type Freeze struct{ ent.Schema }

func (Freeze) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").StorageKey("user_id").SchemaType(map[string]string{dialect.MySQL: "bigint"}).Annotations(entsql.Annotation{Incremental: new(false)}).Immutable(),
		field.String("snapshot_id").MaxLen(32).Default(""),
		field.Int64("as_of_ms").Default(0),
		field.Int64("expires_at_ms").Default(0),
	}
}

func (Freeze) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_freezes"}}
}
