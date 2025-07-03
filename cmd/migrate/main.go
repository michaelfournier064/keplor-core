// Package main provides the database migration command for the Keplor Core API.
// It includes database initialization, model registration, and migration execution
// for setting up the database schema required by the application.
//
// The package is organized into the following components:
//   - Database initialization: Connection establishment and configuration
//   - Model registration: Automatic model registration for migrations
//   - Migration execution: Database schema creation and updates
//
// Example usage:
//
//	go run cmd/migrate/main.go
//	# Will run all database migrations and exit
//
// Dependencies:
//   - common/database: Database connection and migration utilities
//   - internal/auth: User model for migration
//   - internal/token: Token model for migration
//   - internal/email: OutboxEmail model for migration
package main

import (
	"log"

	"github.com/KeplorStudios/keplor-core/common/database"
	"github.com/KeplorStudios/keplor-core/internal/auth"
	"github.com/KeplorStudios/keplor-core/internal/email"
	"github.com/KeplorStudios/keplor-core/internal/token"
)

// main is the entry point for the database migration command.
// It initializes the database connection, registers models, and runs migrations.
func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	database.RegisterModels(
		&auth.User{},
		&token.Token{},
		&email.OutboxEmail{},
	)

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	log.Println("✅ Database migrations completed successfully")
}
