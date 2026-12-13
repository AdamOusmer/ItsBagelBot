// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type EarnedReceipt struct{ ent.Schema }

func (EarnedReceipt) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("batch_id").MaxLen(64).Immutable(),
		field.String("payload_hash").MaxLen(64),
	}
}

func (EarnedReceipt) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_earned_receipts"}}
}
