package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty(),
		field.String("username").
			Optional().
			Nillable().
			Unique(),
		field.String("email").
			Unique(),
		field.String("password_hash").
			Default("").
			Sensitive(),
		field.Int("age").
			Positive(),
		field.String("bio").
			Default(""),
		field.String("avatar_url").
			Optional().
			Nillable(),
		field.String("phone").
			Default(""),
		field.String("job_title").
			Default(""),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("roles", Role.Type),
		edge.To("scanner_transactions", ScannerTransaction.Type),
	}
}
