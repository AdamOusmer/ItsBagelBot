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

type FreezeBalance struct{ ent.Schema }

func (FreezeBalance) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").StorageKey("user_id").SchemaType(map[string]string{dialect.MySQL: "bigint"}).Annotations(entsql.Annotation{Incremental: new(false)}).Immutable(),
		field.String("snapshot_id").MaxLen(32),
		field.Uint64("viewer_id").SchemaType(map[string]string{dialect.MySQL: "bigint"}),
		field.Int64("points"),
		field.Uint64("watch_seconds"),
		field.String("login").Default("").Validate(runeLimit(64)).Annotations(entsql.Annotation{Size: 64}),
		field.String("viewer_name").Default("").Validate(runeLimit(64)).Annotations(entsql.Annotation{Size: 64}),
	}
}

func (FreezeBalance) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id", "snapshot_id", "points", "viewer_id").StorageKey("idx_loyalty_freeze_balances_rank").Annotations(entsql.DescColumns("points")),
		index.Fields("id", "snapshot_id", "login").StorageKey("idx_loyalty_freeze_balances_login"),
	}
}

func (FreezeBalance) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_freeze_balances"}}
}
