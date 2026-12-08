package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Permission represents an action that can be granted for a feature.
type Permission struct {
	ent.Schema
}

func (Permission) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("description").Optional(),
	}
}

func (Permission) Indexes() []ent.Index {
	return []ent.Index{
		index.Edges("feature").Fields("name").Unique(),
	}
}

func (Permission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("feature", Feature.Type).Ref("permissions").Unique().Required(),
		edge.From("roles", Role.Type).Ref("permissions"),
	}
}
