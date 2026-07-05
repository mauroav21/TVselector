package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/maurovilarino/tvselector/backend/config"
	"github.com/maurovilarino/tvselector/backend/models"
	"github.com/maurovilarino/tvselector/backend/router"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load .env file if present (optional — environment vars take precedence).
	_ = godotenv.Load()

	// Load configuration from environment variables.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Open GORM connection to PostgreSQL.
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Run AutoMigrate to create/update tables for all models.
	if err := db.AutoMigrate(&models.User{}, &models.MediaItem{}); err != nil {
		log.Fatalf("failed to run AutoMigrate: %v", err)
	}

	// Set up the Gin router with all routes and middleware.
	r := router.SetupRouter(cfg, db)

	// Start the HTTP server on the configured port.
	addr := ":" + cfg.Port
	log.Printf("Server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
