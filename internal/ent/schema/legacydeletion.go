package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// LegacyDeletion keeps lazy import from bringing back a deleted JSON result.
type LegacyDeletion struct{ ent.Schema }

func (LegacyDeletion) Fields() []ent.Field {
	return []ent.Field{
		field.String("lesson_id").NotEmpty().Immutable(),
		field.Bool("race").Immutable(),
	}
}

func (LegacyDeletion) Indexes() []ent.Index {
	return []ent.Index{index.Fields("lesson_id", "race").Unique()}
}
