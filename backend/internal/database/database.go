package database

import (
	"context"
	"database/sql"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/scibo-demo/backend/ent"
	"github.com/scibo-demo/backend/ent/bettype"
	_ "github.com/lib/pq"
)

// InitDB initializes the database connection and runs migrations
func InitDB(databaseURL string) (*ent.Client, error) {
	// Open a database connection
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed opening connection to postgres: %w", err)
	}

	// Create an ent.Driver from database/sql.DB
	drv := entsql.OpenDB(dialect.Postgres, db)
	client := ent.NewClient(ent.Driver(drv))

	// Run the auto migration tool
	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, fmt.Errorf("failed creating schema resources: %w", err)
	}

	return client, nil
}

// SeedBetTypes seeds the initial bet types into the database
func SeedBetTypes(ctx context.Context, client *ent.Client) error {
	betTypes := []struct {
		Code     string
		Name     string
		Category string
		MinOdds  float64
		MaxOdds  float64
		Desc     string
	}{
		// Size bets
		{"BIG", "大", "size", 1.0, 1.0, "總點數11-17 (不包括圍骰)"},
		{"SMALL", "小", "size", 1.0, 1.0, "總點數4-10 (不包括圍骰)"},
		
		// Parity bets
		{"ODD", "單", "parity", 1.0, 1.0, "總點數為單數"},
		{"EVEN", "雙", "parity", 1.0, 1.0, "總點數為雙數"},
		
		// Sum bets
		{"SUM_4", "總和4", "sum", 60.0, 60.0, "三骰總和為4"},
		{"SUM_5", "總和5", "sum", 30.0, 30.0, "三骰總和為5"},
		{"SUM_6", "總和6", "sum", 17.0, 17.0, "三骰總和為6"},
		{"SUM_7", "總和7", "sum", 12.0, 12.0, "三骰總和為7"},
		{"SUM_8", "總和8", "sum", 8.0, 8.0, "三骰總和為8"},
		{"SUM_9", "總和9", "sum", 6.0, 6.0, "三骰總和為9"},
		{"SUM_10", "總和10", "sum", 6.0, 6.0, "三骰總和為10"},
		{"SUM_11", "總和11", "sum", 6.0, 6.0, "三骰總和為11"},
		{"SUM_12", "總和12", "sum", 6.0, 6.0, "三骰總和為12"},
		{"SUM_13", "總和13", "sum", 8.0, 8.0, "三骰總和為13"},
		{"SUM_14", "總和14", "sum", 12.0, 12.0, "三骰總和為14"},
		{"SUM_15", "總和15", "sum", 17.0, 17.0, "三骰總和為15"},
		{"SUM_16", "總和16", "sum", 30.0, 30.0, "三骰總和為16"},
		{"SUM_17", "總和17", "sum", 60.0, 60.0, "三骰總和為17"},
		
		// Single dice
		{"SINGLE_1", "單骰1", "single", 1.0, 3.0, "至少一骰為1"},
		{"SINGLE_2", "單骰2", "single", 1.0, 3.0, "至少一骰為2"},
		{"SINGLE_3", "單骰3", "single", 1.0, 3.0, "至少一骰為3"},
		{"SINGLE_4", "單骰4", "single", 1.0, 3.0, "至少一骰為4"},
		{"SINGLE_5", "單骰5", "single", 1.0, 3.0, "至少一骰為5"},
		{"SINGLE_6", "單骰6", "single", 1.0, 3.0, "至少一骰為6"},
		
		// Double dice
		{"DOUBLE_1", "雙骰1", "double", 10.0, 10.0, "至少兩骰為1"},
		{"DOUBLE_2", "雙骰2", "double", 10.0, 10.0, "至少兩骰為2"},
		{"DOUBLE_3", "雙骰3", "double", 10.0, 10.0, "至少兩骰為3"},
		{"DOUBLE_4", "雙骰4", "double", 10.0, 10.0, "至少兩骰為4"},
		{"DOUBLE_5", "雙骰5", "double", 10.0, 10.0, "至少兩骰為5"},
		{"DOUBLE_6", "雙骰6", "double", 10.0, 10.0, "至少兩骰為6"},
		
		// Triple dice
		{"TRIPLE_1", "圍骰1", "triple", 180.0, 180.0, "三骰皆為1"},
		{"TRIPLE_2", "圍骰2", "triple", 180.0, 180.0, "三骰皆為2"},
		{"TRIPLE_3", "圍骰3", "triple", 180.0, 180.0, "三骰皆為3"},
		{"TRIPLE_4", "圍骰4", "triple", 180.0, 180.0, "三骰皆為4"},
		{"TRIPLE_5", "圍骰5", "triple", 180.0, 180.0, "三骰皆為5"},
		{"TRIPLE_6", "圍骰6", "triple", 180.0, 180.0, "三骰皆為6"},
		{"ANY_TRIPLE", "任意圍骰", "triple", 30.0, 30.0, "三骰點數相同"},
		
		// Combinations
		{"COMBO_1_2", "組合1-2", "combination", 6.0, 6.0, "兩骰分別為1和2"},
		{"COMBO_1_3", "組合1-3", "combination", 6.0, 6.0, "兩骰分別為1和3"},
		{"COMBO_1_4", "組合1-4", "combination", 6.0, 6.0, "兩骰分別為1和4"},
		{"COMBO_1_5", "組合1-5", "combination", 6.0, 6.0, "兩骰分別為1和5"},
		{"COMBO_1_6", "組合1-6", "combination", 6.0, 6.0, "兩骰分別為1和6"},
		{"COMBO_2_3", "組合2-3", "combination", 6.0, 6.0, "兩骰分別為2和3"},
		{"COMBO_2_4", "組合2-4", "combination", 6.0, 6.0, "兩骰分別為2和4"},
		{"COMBO_2_5", "組合2-5", "combination", 6.0, 6.0, "兩骰分別為2和5"},
		{"COMBO_2_6", "組合2-6", "combination", 6.0, 6.0, "兩骰分別為2和6"},
		{"COMBO_3_4", "組合3-4", "combination", 6.0, 6.0, "兩骰分別為3和4"},
		{"COMBO_3_5", "組合3-5", "combination", 6.0, 6.0, "兩骰分別為3和5"},
		{"COMBO_3_6", "組合3-6", "combination", 6.0, 6.0, "兩骰分別為3和6"},
		{"COMBO_4_5", "組合4-5", "combination", 6.0, 6.0, "兩骰分別為4和5"},
		{"COMBO_4_6", "組合4-6", "combination", 6.0, 6.0, "兩骰分別為4和6"},
		{"COMBO_5_6", "組合5-6", "combination", 6.0, 6.0, "兩骰分別為5和6"},
	}

	for _, bt := range betTypes {
		// Check if bet type already exists
		exists, err := client.BetType.
			Query().
			Where(bettype.Code(bt.Code)).
			Exist(ctx)
		
		if err != nil {
			return fmt.Errorf("failed checking bet type existence: %w", err)
		}
		
		if !exists {
			_, err := client.BetType.
				Create().
				SetCode(bt.Code).
				SetName(bt.Name).
				SetCategory(bt.Category).
				SetMinOdds(bt.MinOdds).
				SetMaxOdds(bt.MaxOdds).
				SetNillableDescription(&bt.Desc).
				Save(ctx)
			
			if err != nil {
				return fmt.Errorf("failed creating bet type %s: %w", bt.Code, err)
			}
		}
	}
	
	return nil
}