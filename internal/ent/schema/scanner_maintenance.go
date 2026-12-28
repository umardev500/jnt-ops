package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ScannerMaintenance stores an issue report and its repair lifecycle.
type ScannerMaintenance struct {
	ent.Schema
}

func (ScannerMaintenance) Fields() []ent.Field {
	return []ent.Field{
		field.String("issue").NotEmpty(),
		field.Enum("status").Values("reported", "in_progress", "completed").Default("reported"),
		field.String("diagnosis").Default(""),
		field.String("repair_notes").Default(""),
		field.String("service_provider").Default(""),
		field.Int("cost_cents").Optional().Nillable().NonNegative(),
		field.Int("reported_by_id").Positive(),
		field.Time("reported_at").Default(time.Now).Immutable(),
		field.Time("started_at").Optional().Nillable(),
		field.Time("completed_at").Optional().Nillable(),
	}
}

func (ScannerMaintenance) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("scanner", Scanner.Type).Ref("maintenance_records").Unique().Required(),
		edge.From("reporter", User.Type).Ref("reported_maintenance").Field("reported_by_id").Unique().Required(),
		edge.To("steps", ScannerMaintenanceStep.Type),
	}
}

func (ScannerMaintenance) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status", "reported_at"),
		index.Fields("reported_by_id", "reported_at"),
	}
}
