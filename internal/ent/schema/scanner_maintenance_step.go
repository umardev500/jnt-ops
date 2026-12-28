package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type ScannerMaintenanceStep struct {
	ent.Schema
}

func (ScannerMaintenanceStep) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("status").Values("reported", "in_progress", "completed").Immutable(),
		field.Int("actor_id").Positive().Immutable(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.String("diagnosis").Default("").Immutable(),
		field.String("repair_notes").Default("").Immutable(),
		field.String("service_provider").Default("").Immutable(),
		field.Int("cost_cents").Optional().Nillable().NonNegative().Immutable(),
	}
}

func (ScannerMaintenanceStep) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("maintenance", ScannerMaintenance.Type).Ref("steps").Unique().Required().Immutable(),
		edge.From("actor", User.Type).Ref("maintenance_steps").Field("actor_id").Unique().Required().Immutable(),
	}
}

func (ScannerMaintenanceStep) Indexes() []ent.Index {
	return []ent.Index{index.Edges("maintenance")}
}
