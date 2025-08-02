// internal/routes/routes.go
package routes

import (
	"database/sql"

	"github.com/MbuguaNgigi50/Teampulse2.0/internal/config"
	"github.com/MbuguaNgigi50/Teampulse2.0/internal/handlers"
	"github.com/MbuguaNgigi50/Teampulse2.0/internal/middleware"
	"github.com/MbuguaNgigi50/Teampulse2.0/internal/repositories"
	"github.com/MbuguaNgigi50/Teampulse2.0/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

func SetupRoutes(router *gin.Engine, db *sql.DB, redisClient *redis.Client, cfg *config.Config) {
	// Middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "github.com/MbuguaNgigi50/Teampulse2.0",
		})
	})

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, redisClient, cfg)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)

	// API routes
	api := router.Group("/api/v1")
	{
		// Public routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			protected.POST("/auth/logout", authHandler.Logout)
			protected.GET("/profile", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"user_id":    c.GetString("user_id"),
					"tenant_id":  c.GetString("tenant_id"),
					"user_email": c.GetString("user_email"),
				})
			})
		}
	}
}
