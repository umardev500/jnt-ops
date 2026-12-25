package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Scanner represents a company-owned handheld scanner.
type Scanner struct {
	ent.Schema
}

func (Scanner) Fields() []ent.Field {
	return []ent.Field{
		field.String("asset_tag").NotEmpty().Unique(),
		field.String("name").NotEmpty(),
		field.String("model").Optional(),
		field.String("serial_number").Optional().Nillable().Unique(),
		field.String("android_id").Optional().Nillable().Unique(),
		field.String("manufacturer").Default(""),
		field.String("brand").Default(""),
		field.String("device").Default(""),
		field.String("product").Default(""),
		field.String("android_version").Default(""),
		field.Int("sdk_int").Default(0).NonNegative(),
		field.Time("deleted_at").Optional().Nillable(),
		field.Int("deleted_by_id").Optional().Nillable().Positive(),
		field.Enum("status").
			Values("available", "in_use", "maintenance", "broken").
			Default("available"),
	}
}

func (Scanner) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("transactions", ScannerTransaction.Type),
		edge.To("maintenance_records", ScannerMaintenance.Type),
	}
}
