// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"time"

	"ItsBagelBot/internal/domain/event/data"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type CounterEntry struct {
	ent.Schema
}

func (CounterEntry) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("user_id").Immutable(),

		field.String("name").NotEmpty().Validate(runeLimit(counterTextSize)).Annotations(entsql.Annotation{Size: counterTextSize}),

		field.String("command").Default("").Immutable().Validate(runeLimit(counterTextSize)).Annotations(entsql.Annotation{Size: counterTextSize}),

		field.Uint64("viewer_id").Immutable(),

		field.String("viewer_login").Optional().Validate(runeLimit(counterTextSize)).Annotations(entsql.Annotation{Size: counterTextSize}),
		field.String("viewer_name").Optional().Validate(runeLimit(counterTextSize)).Annotations(entsql.Annotation{Size: counterTextSize}),

		field.Int64("value").Default(0).NonNegative().Max(data.MaxCounter),

		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (CounterEntry) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "name", "command", "viewer_id").
			Unique(),
	}
}

func (CounterEntry) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Checks(map[string]string{"counter_entry_value_exact_range": "value >= 0 AND value <= 9223372036854775807"})}
}
