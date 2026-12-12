// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type WatchRetention struct{ ent.Schema }

func (WatchRetention) Fields() []ent.Field {
	return []ent.Field{
		field.Int32("id").Annotations(entsql.Annotation{Incremental: new(false)}).Immutable(),
		field.Int64("finalized_window_ms"),
	}
}

func (WatchRetention) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_watch_retention"}}
}
