package main

import (
	"log"

	"github.com/KeplorStudios/keplor-core/common/database"
	"github.com/KeplorStudios/keplor-core/internal/auth"
	"github.com/KeplorStudios/keplor-core/internal/token"
)

// main is the entry point for the database migration command.
func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	database.RegisterModels(
		&auth.User{},
		&token.Token{},
	)

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	log.Println("✅ Database migrations completed successfully")
}
