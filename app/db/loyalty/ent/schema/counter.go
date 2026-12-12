// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"errors"
	"time"
	"unicode/utf8"

	"ItsBagelBot/internal/domain/event/data"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

const counterTextSize = 64

type Counter struct {
	ent.Schema
}

func runeLimit(limit int) func(string) error {
	return func(s string) error {
		if utf8.RuneCountInString(s) > limit {
			return errors.New("value is greater than the required length")
		}
		return nil
	}
}

func (Counter) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("user_id").Immutable(),

		field.String("name").NotEmpty().Validate(runeLimit(counterTextSize)).Annotations(entsql.Annotation{Size: counterTextSize}),

		field.String("scope").Default("channel"),

		field.Int64("value").Default(0).NonNegative().Max(data.MaxCounter),

		field.Time("created_at").Default(time.Now),

		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (Counter) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "name").
			Unique(),
		index.Fields("name", "value"),
	}
}

func (Counter) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Checks(map[string]string{"counter_value_exact_range": "value >= 0 AND value <= 9223372036854775807"})}
}
