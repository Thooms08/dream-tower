package main

import (
	"fmt"
	"log"

	"dreamtower/config"
	"dreamtower/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// ── 1. Load environment variables ────────────────────────────────────────
	if err := config.LoadEnv(); err != nil {
		log.Fatalf("Failed to load environment: %v", err)
	}

	// ── 2. Connect to all databases and run migrations ────────────────────────
	config.ConnectDatabases()

	// ── 3. Initialize Google OAuth2 configuration ────────────────────────────
	config.InitGoogleOAuth()

	// ── 4. Set Gin mode based on environment ─────────────────────────────────
	if config.App.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// ── 5. Create Gin engine and register routes ──────────────────────────────
	r := gin.Default()
	routes.RegisterRoutes(r)

	// ── 6. Start HTTP server ──────────────────────────────────────────────────
	addr := fmt.Sprintf(":%s", config.App.AppPort)
	log.Printf("[%s] Server starting on http://localhost%s (env: %s)",
		config.App.AppName, addr, config.App.AppEnv,
	)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
