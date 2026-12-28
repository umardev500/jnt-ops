package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ScannerTransaction records one checkout and its eventual return.
type ScannerTransaction struct {
	ent.Schema
}

func (ScannerTransaction) Fields() []ent.Field {
	return []ent.Field{
		field.Time("checked_out_at").Default(time.Now),
		field.Time("returned_at").Optional().Nillable(),
		field.String("checkout_photo_url").Optional().Nillable(),
		field.String("return_photo_url").Optional().Nillable(),
	}
}

func (ScannerTransaction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("scanner", Scanner.Type).Ref("transactions").Unique().Required(),
		edge.From("user", User.Type).Ref("scanner_transactions").Unique().Required(),
	}
}
