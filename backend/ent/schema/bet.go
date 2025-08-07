package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Bet holds the schema definition for the Bet entity.
type Bet struct {
	ent.Schema
}

// Fields of the Bet.
func (Bet) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("game_session_id", uuid.UUID{}),
		field.UUID("bet_type_id", uuid.UUID{}),
		field.String("bet_value").
			NotEmpty().
			MaxLen(50),
		field.Float("amount").
			Min(0),
		field.Float("odds").
			Min(0),
		field.Float("payout").
			Default(0).
			Min(0),
		field.Bool("is_win").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the Bet.
func (Bet) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("game_session", GameSession.Type).
			Ref("bets").
			Field("game_session_id").
			Required().
			Unique(),
		edge.From("bet_type", BetType.Type).
			Ref("bets").
			Field("bet_type_id").
			Required().
			Unique(),
	}
}

// Indexes of the Bet.
func (Bet) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("game_session_id"),
		index.Fields("bet_type_id"),
		index.Fields("is_win"),
		index.Fields("created_at"),
	}
}