package api

import (
	"github.com/gin-gonic/gin"
	"github.com/scibo-demo/backend/ent"
	"github.com/scibo-demo/backend/internal/api/handlers"
	"github.com/scibo-demo/backend/internal/api/middleware"
	"github.com/scibo-demo/backend/internal/services"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, client *ent.Client) {
	// Apply CORS middleware
	router.Use(middleware.CORS())

	// Create services
	gameService := services.NewGameService(client)

	// Create handlers
	gameHandler := handlers.NewGameHandler(gameService)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Game routes
		game := v1.Group("/game")
		{
			game.POST("/new", gameHandler.NewGame)
			game.POST("/bet", gameHandler.PlaceBet)
			game.POST("/roll", gameHandler.RollDice)
			game.POST("/reset", gameHandler.ResetRound)
			game.GET("/history", gameHandler.GetGameHistory)
		}

		// Health check
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "healthy",
			})
		})
	}
}