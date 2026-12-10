package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuditEvent records an authenticated write request. ActorID is intentionally
// not an edge so audit history remains after a user is deleted.
type AuditEvent struct {
	ent.Schema
}

func (AuditEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int("actor_id").Positive(),
		field.String("action").NotEmpty(),
		field.String("resource").NotEmpty(),
		field.String("resource_id").Optional().Nillable(),
		field.String("method").NotEmpty(),
		field.String("path").NotEmpty(),
		field.Int("status_code").Positive(),
		field.String("ip_address").Optional().Nillable(),
		field.String("user_agent").Optional().Nillable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (AuditEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("created_at"),
		index.Fields("actor_id", "created_at"),
		index.Fields("resource", "created_at"),
	}
}
