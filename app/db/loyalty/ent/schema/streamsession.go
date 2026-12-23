// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// StreamSession must stay free of viewer data and of anything read from Twitch's API: rows live as long as the account.
type StreamSession struct{ ent.Schema }

func (StreamSession) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("user_id").Immutable(),
		field.Int64("started_at_ms").Immutable(),
		field.Int64("ended_at_ms").Default(0),
		field.Int64("messages_before").Immutable(),
		field.Int64("answered_before").Immutable(),
		field.Int64("redemptions_before").Immutable(),
		field.Int64("points_before").Immutable(),
		field.Int64("messages").Default(0),
		field.Int64("answered").Default(0),
		field.Int64("redemptions").Default(0),
		field.Int64("points").Default(0),
	}
}

func (StreamSession) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_id", "started_at_ms").Unique()}
}

func (StreamSession) Annotations() []entschema.Annotation {
	return []entschema.Annotation{entsql.Annotation{Table: "loyalty_stream_sessions"}}
}
