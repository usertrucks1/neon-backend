package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/neonev/backend/internal/config"
	"github.com/neonev/backend/internal/handlers"
	"github.com/neonev/backend/internal/middleware"
)

func main() {
	cfg := config.Load()

	// Set Gin mode
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// ── Global middleware ────────────────────────────────────────
	r.Use(middleware.Logger())
	r.Use(middleware.CORS(cfg.FrontendURL))
	r.Use(gin.Recovery()) // recover from panics

	// ── Health check (no versioning, no auth) ───────────────────
	r.GET("/health", handlers.HealthCheck)

	// ── API v1 routes ────────────────────────────────────────────
	v1 := r.Group("/api/v1")
	{
		v1.GET("/hello", handlers.Hello)

		// Add your route groups here:
		// users := v1.Group("/users")
		// {
		// 	users.POST("/register", handlers.Register)
		// 	users.POST("/login",    handlers.Login)
		// }
	}

	// ── 404 handler ──────────────────────────────────────────────
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"error": "route not found"})
	})

	log.Printf("🚀 Server running on :%s (env: %s)", cfg.Port, cfg.Env)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
