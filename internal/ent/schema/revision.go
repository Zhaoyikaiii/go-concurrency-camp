package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Revision is one saved answer, restore, or grading result for a lesson.
type Revision struct{ ent.Schema }

func (Revision) Fields() []ent.Field {
	return []ent.Field{
		field.String("lesson_id").NotEmpty().Immutable(),
		field.String("kind").NotEmpty().Immutable(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.String("source").Optional().Nillable().Immutable().SchemaType(map[string]string{"sqlite3": "text"}),
		field.String("state").Optional().Immutable(),
		field.Bool("race").Default(false).Immutable(),
		field.String("digest").Optional().Immutable(),
		field.Bytes("result").Optional().Immutable(),
	}
}

func (Revision) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("lesson_id", "id"),
		index.Fields("lesson_id", "race", "id"),
	}
}
