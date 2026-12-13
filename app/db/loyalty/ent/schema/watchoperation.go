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

type WatchOperation struct{ ent.Schema }

func (WatchOperation) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("operation_id").MaxLen(64).Immutable(),
		field.String("payload_hash").MaxLen(64),
		field.Uint64("user_id").SchemaType(map[string]string{dialect.MySQL: "bigint"}),
		field.Int64("created_at"),
		field.Int64("window_started_at_ms").Default(0),
		field.Int32("completed").Default(1),
	}
}

func (WatchOperation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("created_at").StorageKey("idx_loyalty_watch_operations_created"),
		index.Fields("window_started_at_ms", "created_at").StorageKey("idx_loyalty_watch_operations_window"),
	}
}

func (WatchOperation) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_watch_operations"}}
}
