package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// BetType holds the schema definition for the BetType entity.
type BetType struct {
	ent.Schema
}

// Fields of the BetType.
func (BetType) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.String("code").
			Unique().
			NotEmpty().
			MaxLen(30),
		field.String("name").
			NotEmpty().
			MaxLen(100),
		field.String("category").
			NotEmpty().
			MaxLen(50),
		field.Float("min_odds").
			Min(0),
		field.Float("max_odds").
			Min(0),
		field.Text("description").
			Optional().
			Nillable(),
		field.Bool("is_active").
			Default(true),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the BetType.
func (BetType) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("bets", Bet.Type),
	}
}

// Indexes of the BetType.
func (BetType) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
		index.Fields("category"),
		index.Fields("is_active"),
	}
}