package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// DiceResult holds the schema definition for the DiceResult entity.
type DiceResult struct {
	ent.Schema
}

// Fields of the DiceResult.
func (DiceResult) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_session_id", uuid.UUID{}).
			Unique(),
		field.Int("dice1").
			Min(1).
			Max(6),
		field.Int("dice2").
			Min(1).
			Max(6),
		field.Int("dice3").
			Min(1).
			Max(6),
		field.Int("total").
			Min(3).
			Max(18),
		field.String("combination_type").
			NotEmpty().
			MaxLen(50),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the DiceResult.
func (DiceResult) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game_session", GameSession.Type).
			Ref("dice_result").
			Field("game_session_id").
			Required().
			Unique(),
	}
}

// Indexes of the DiceResult.
func (DiceResult) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_session_id"),
		index.Fields("total"),
		index.Fields("combination_type"),
	}
}