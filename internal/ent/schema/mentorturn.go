package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type MentorTurn struct{ ent.Schema }

func (MentorTurn) Fields() []ent.Field {
	return []ent.Field{
		field.String("session_id").NotEmpty().Immutable(),
		field.String("lesson_id").NotEmpty().Immutable(),
		field.String("question").NotEmpty().Immutable(),
		field.Enum("language").Values("en", "zh-CN").Default("en").Immutable(),
		field.Int("hint_level").NonNegative().Default(0),
		field.Bool("focused").Default(false),
		field.Time("active_at").Optional().Nillable(),
		field.String("reply").Optional(),
		field.Time("answered_at").Optional().Nillable(),
	}
}

func (MentorTurn) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("active_at"),
		index.Fields("session_id", "lesson_id", "answered_at"),
	}
}
