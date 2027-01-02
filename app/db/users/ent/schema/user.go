// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package schema

import (
	"context"
	"time"

	"ItsBagelBot/internal/domain/consent"
	"ItsBagelBot/internal/domain/lifecycle"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {

	return []ent.Field{

		field.Uint64("id").Unique().Immutable(),

		field.String("username").NotEmpty(),

		field.String("display_name").Default("").MaxRuneLen(64),

		field.String("email").NotEmpty().Unique().Sensitive(),

		field.Bytes("email_enc").Optional().Sensitive(),

		field.Int64("state_revision").Default(1).Positive(),

		field.Bool("is_active").Default(true),
		field.JSON("lifecycle", &lifecycle.State{}).Optional(),
		field.String("lifecycle_state").Default(""),
		field.Bool("lifecycle_projection_pending").Default(false),
		field.Bool("lifecycle_migration_pending").Default(false),
		field.Time("dormant_after").Optional().Nillable(),
		field.Time("lifecycle_due_at").Optional().Nillable(),
		field.Time("notice_due_at").Optional().Nillable(),

		field.Bool("banned").Default(false),

		field.Enum("status").
			Values("free", "paid", "vip").
			Default("free"),

		field.String("locale").Default("en").MaxLen(8),

		field.Bool("commands_page_hidden").Default(false),
		field.Bool("leaderboard_page_hidden").Default(false),
		field.Bool("songqueue_page_hidden").Default(false),

		field.String("creator_code").Optional().Nillable().MaxLen(64),

		field.String("subscription_source").Default(""),
		field.Time("subscription_expires_at").Optional().Nillable(),
		field.String("subscription_ref").Optional().Nillable(),
		field.Bool("subscription_cancel_pending").Default(false),
		field.Bool("subscription_payment_failed").Default(false),
		field.Time("staff_paid_until").Optional().Nillable(),
		field.Time("billing_event_at").Optional().Nillable(),
		field.String("billing_event_id").Optional().Nillable(),

		field.Uint32("gifts_sent").Default(0),

		field.Bool("onboarded").Default(false),

		field.String("terms_version").Default("").MaxLen(64),
		field.Enum("marketing_status").
			Values(string(consent.None), string(consent.Granted), string(consent.Withdrawn)).
			Default(string(consent.None)),
		field.Time("marketing_status_at").Optional().Nillable(),
		field.Bool("session_replay").Optional().Nillable(),

		field.Bool("test_account").Default(false),

		field.Bool("alpha").Default(false),

		field.Time("created_at").Default(time.Now),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}

}

func (User) Edges() []ent.Edge {

	return []ent.Edge{

		edge.To("tokens", Tokens.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			}),
		edge.To("premium_grants", PremiumGrant.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			}),
		edge.To("device_grants", DeviceGrant.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			}),
		edge.To("authorization_codes", AuthorizationCode.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			}),
		edge.To("terms_acceptances", TermsAcceptance.Type).Immutable().
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
		edge.To("marketing_consents", MarketingConsent.Type).Immutable().
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
		edge.To("marketing_sends", MarketingSend.Type).Immutable().
			Annotations(entsql.Annotation{OnDelete: entsql.Cascade}),
		edge.To("voice_usage", VoiceUsage.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("voice_usage_receipts", VoiceUsageReceipt.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status", "subscription_source", "subscription_expires_at"),

		// Must stay non-unique: a rename frees the old login while our row still carries it.
		index.Fields("username"),
		index.Fields("lifecycle_state", "dormant_after", "id"),
		index.Fields("lifecycle_state", "lifecycle_due_at", "id"),
		index.Fields("notice_due_at", "id"),
		index.Fields("lifecycle_projection_pending", "id"),
		index.Fields("lifecycle_migration_pending", "id"),
		index.Fields("marketing_status", "id"),
	}
}

// Hooks assigns revision increments in the same SQL mutation as every update.
// It covers bulk updates and transactional clients, not only publication paths.
func (User) Hooks() []ent.Hook {
	return []ent.Hook{func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) {
				if err := m.SetField("state_revision", int64(1)); err != nil {
					return nil, err
				}
			}
			if m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
				// A delivery acknowledgment changes no account read-model state.
				markerOnly := false
				if value, exists := m.Field("lifecycle_projection_pending"); exists && value == false {
					markerOnly = true
					for _, name := range m.Fields() {
						if name != "lifecycle_projection_pending" && name != "updated_at" {
							markerOnly = false
						}
					}
				}
				if markerOnly {
					return next.Mutate(ctx, m)
				}
				if err := m.ResetField("state_revision"); err != nil {
					return nil, err
				}
				if err := m.AddField("state_revision", int64(1)); err != nil {
					return nil, err
				}
			}
			return next.Mutate(ctx, m)
		})
	}}
}
