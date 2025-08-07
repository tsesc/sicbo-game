package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// GameStatistics holds the schema definition for the GameStatistics entity.
type GameStatistics struct {
	ent.Schema
}

// Fields of the GameStatistics.
func (GameStatistics) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),
		field.Time("stat_date").
			Unique(),
		field.Int("total_games").
			Default(0).
			Min(0),
		field.Int("total_bets").
			Default(0).
			Min(0),
		field.Float("total_wagered").
			Default(0).
			Min(0),
		field.Float("total_payout").
			Default(0).
			Min(0),
		field.JSON("hot_numbers", map[string]interface{}{}).
			Optional(),
		field.JSON("cold_numbers", map[string]interface{}{}).
			Optional(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the GameStatistics.
func (GameStatistics) Edges() []ent.Edge {
	return []ent.Edge{}
}

// Indexes of the GameStatistics.
func (GameStatistics) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("stat_date").Unique(),
	}
}