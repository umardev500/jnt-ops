package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuthSession records one login session and its logout or revocation lifecycle.
type AuthSession struct {
	ent.Schema
}

func (AuthSession) Fields() []ent.Field {
	return []ent.Field{
		field.String("session_key").NotEmpty().Unique().Immutable(),
		field.String("ip_address").Optional().Nillable().Immutable(),
		field.String("user_agent").Optional().Nillable().Immutable(),
		field.Time("logged_in_at").Default(time.Now).Immutable(),
		field.Time("expires_at"),
		field.Time("logged_out_at").Optional().Nillable(),
		field.Int("logged_out_by_id").Optional().Nillable().Positive(),
		field.String("logout_reason").Default(""),
	}
}

func (AuthSession) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("auth_sessions").Unique().Required().Immutable(),
		edge.From("logged_out_by", User.Type).Ref("ended_auth_sessions").Field("logged_out_by_id").Unique(),
	}
}

func (AuthSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("logged_in_at"),
		index.Fields("expires_at", "logged_out_at"),
	}
}
