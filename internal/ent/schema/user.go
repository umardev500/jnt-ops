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
			NotEmpty().
			Unique(),
		field.String("email").
			NotEmpty().
			Unique(),
		field.String("password_hash").
			NotEmpty().
			Sensitive(),
		field.Int("age").
			Optional().
			Nillable().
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
		field.Time("deleted_at").
			Optional().
			Nillable(),
		field.Int("deleted_by_id").
			Optional().
			Nillable().
			Positive(),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("roles", Role.Type),
		edge.To("scanner_transactions", ScannerTransaction.Type),
		edge.To("reported_maintenance", ScannerMaintenance.Type),
		edge.To("maintenance_steps", ScannerMaintenanceStep.Type),
		edge.To("auth_sessions", AuthSession.Type),
		edge.To("ended_auth_sessions", AuthSession.Type),
		edge.To("updated_settings", SystemSetting.Type),
	}
}
