// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Snapshot struct{ ent.Schema }

func (Snapshot) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").StorageKey("user_id").SchemaType(map[string]string{dialect.MySQL: "bigint"}).Annotations(entsql.Annotation{Incremental: new(false)}).Immutable(),
		field.String("snapshot_id").MaxLen(32),
		field.Int64("expires_at_ms"),
		field.Int64("as_of_ms"),
		field.Bytes("owner").SchemaType(map[string]string{dialect.MySQL: "varbinary(255)"}).Optional(),
		field.Int32("pruning").Default(0),
	}
}

func (Snapshot) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("expires_at_ms").StorageKey("idx_loyalty_snapshots_ends"),
		index.Fields("id", "owner").StorageKey("idx_loyalty_snapshots_owner").Unique(),
	}
}

func (Snapshot) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_snapshots"}}
}
