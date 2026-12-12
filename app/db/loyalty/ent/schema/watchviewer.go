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

type WatchViewer struct{ ent.Schema }

func (WatchViewer) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("award_id").MaxLen(64).Immutable(),
		field.Uint64("user_id").SchemaType(map[string]string{dialect.MySQL: "bigint"}),
		field.Int64("created_at"),
		field.Int64("window_started_at_ms").Default(0),
	}
}

func (WatchViewer) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("created_at").StorageKey("idx_loyalty_watch_viewers_created"),
		index.Fields("window_started_at_ms", "created_at").StorageKey("idx_loyalty_watch_viewers_window"),
	}
}

func (WatchViewer) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_watch_viewers"}}
}
