// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"ItsBagelBot/pkg/entutil"
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
)

type CounterOffset struct {
	ent.Schema
}

func (CounterOffset) Fields() []ent.Field {
	return entutil.OffsetFields()
}

func (CounterOffset) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_counter_offsets"}}
}
