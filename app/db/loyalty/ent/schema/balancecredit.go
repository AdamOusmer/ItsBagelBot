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

type BalanceCredit struct{ ent.Schema }

func (BalanceCredit) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").StorageKey("user_id").SchemaType(map[string]string{dialect.MySQL: "bigint"}).Annotations(entsql.Annotation{Incremental: new(false)}).Immutable(),
		field.Bytes("key_hash").SchemaType(map[string]string{dialect.MySQL: "binary(32)"}),
		field.Bytes("payload_hash").SchemaType(map[string]string{dialect.MySQL: "binary(32)"}),
		field.Int64("account_created_at"),
		field.Bytes("balance_reply").SchemaType(map[string]string{dialect.MySQL: "blob"}),
		field.Int64("created_at"),
	}
}

func (BalanceCredit) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("created_at").StorageKey("idx_loyalty_balance_credits_created"),
	}
}

func (BalanceCredit) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_balance_credits"}}
}
