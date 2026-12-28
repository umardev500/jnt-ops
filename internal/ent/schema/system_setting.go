package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// SystemSetting stores system-wide runtime settings that administrators can change.
type SystemSetting struct {
	ent.Schema
}

func (SystemSetting) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("updated_by", User.Type).
			Ref("updated_settings").
			Field("updated_by_id").
			Unique().
			Required(),
	}
}

func (SystemSetting) Fields() []ent.Field {
	return []ent.Field{
		field.String("key").NotEmpty().Unique().Immutable(),
		field.String("value").NotEmpty(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
		field.Int("updated_by_id").Positive(),
	}
}
