package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Transaction holds the schema definition for the Transaction entity.
type Transaction struct {
	ent.Schema
}

// Fields of the Transaction.
func (Transaction) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.UUID("player_id", uuid.UUID{}),
		field.UUID("game_session_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.Enum("transaction_type").
			Values("bet", "payout", "deposit", "withdraw"),
		field.Float("amount"),
		field.Float("balance_before"),
		field.Float("balance_after"),
		field.Text("description").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the Transaction.
func (Transaction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("player", Player.Type).
			Ref("transactions").
			Field("player_id").
			Required().
			Unique(),
		edge.From("game_session", GameSession.Type).
			Ref("transactions").
			Field("game_session_id").
			Unique(),
	}
}

// Indexes of the Transaction.
func (Transaction) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("player_id"),
		index.Fields("game_session_id"),
		index.Fields("transaction_type"),
		index.Fields("created_at"),
	}
}