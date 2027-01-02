// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"ItsBagelBot/pkg/entutil"
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
)

type DeliveryOffset struct {
	ent.Schema
}

func (DeliveryOffset) Fields() []ent.Field {
	return entutil.OffsetFields()
}

func (DeliveryOffset) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "command_delivery_offsets"}}
}
