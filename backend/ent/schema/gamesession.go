package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// GameSession holds the schema definition for the GameSession entity.
type GameSession struct {
	ent.Schema
}

// Fields of the GameSession.
func (GameSession) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("player_id", uuid.UUID{}),
		field.Enum("status").
			Values("betting", "rolling", "finished", "cancelled").
			Default("betting"),
		field.Float("total_bet_amount").
			Default(0).
			Min(0),
		field.Float("total_payout").
			Default(0).
			Min(0),
		field.Time("started_at").
			Default(time.Now).
			Immutable(),
		field.Time("ended_at").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the GameSession.
func (GameSession) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("player", Player.Type).
			Ref("game_sessions").
			Field("player_id").
			Required().
			Unique(),
		edge.To("bets", Bet.Type),
		edge.To("dice_result", DiceResult.Type).
			Unique(),
		edge.To("transactions", Transaction.Type),
	}
}

// Indexes of the GameSession.
func (GameSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("player_id"),
		index.Fields("status"),
		index.Fields("started_at"),
	}
}