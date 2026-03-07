// Package database provides database connection and migration utilities for the Keplor Core API.
// It includes PostgreSQL connection management, automatic model registration, and migration functionality.
//
// The package is organized into the following components:
//   - Connection management: Database connection establishment and configuration
//   - Model registration: Automatic model registration for migrations
//   - Migration utilities: Database schema migration and table creation
//   - Error handling: Database-specific error types and handling
//
// Example usage:
//
//	db, err := database.InitDB()
//	if err != nil {
//	    // Handle connection error
//	}
//	database.RegisterModels(&User{}, &Token{})
//	if err := database.RunMigrations(db); err != nil {
//	    // Handle migration error
//	}
//
// Dependencies:
//   - gorm.io/gorm: ORM for database operations
//   - gorm.io/driver/postgres: PostgreSQL driver
//   - common/errors: Error types and HTTP error handling
package database

import (
	"fmt"
	"net/http"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/KeplorStudios/keplor-core/common/errors"
)

var (
	// registeredModels stores models for automatic migration
	registeredModels []interface{} // Slice of model structs registered for database migration
)

// RegisterModels adds multiple models to the automatic migration list.
// It stores models for later automatic migration when RunMigrations is called.
//
// Parameters:
//   - models: Variable number of model structs to register for migration
//
// Example:
//
//	database.RegisterModels(&User{}, &Token{}, &Email{})
func RegisterModels(models ...interface{}) {
	registeredModels = append(registeredModels, models...)
}

// GetRegisteredModelCount returns the number of registered models.
// It provides a count of all models that have been registered for migration.
//
// Returns:
//   - int: Number of registered models
//
// Example:
//
//	count := database.GetRegisteredModelCount()
//	log.Info("Registered models for migration", "count", count)
func GetRegisteredModelCount() int {
	return len(registeredModels)
}

// GetRegisteredModels returns the Go type names of all registered models.
// It provides a list of model type names (e.g. "*auth.User", "*token.Token") that have been registered for migration.
//
// Returns:
//   - []string: Slice of registered model type names
//
// Example:
//
//	modelTypes := database.GetRegisteredModels()
//	log.Info("Registered models for migration", "models", modelTypes)
func GetRegisteredModels() []string {
	modelNames := make([]string, len(registeredModels))
	for i, model := range registeredModels {
		modelNames[i] = fmt.Sprintf("%T", model)
	}
	return modelNames
}

// InitDB establishes a PostgreSQL connection using DATABASE_URL.
// It creates a GORM database connection with PostgreSQL driver and returns
// an error if connection fails or DATABASE_URL is not set.
//
// Returns:
//   - *gorm.DB: Database connection instance
//   - error: HTTPError if connection fails or DATABASE_URL is not set
//
// Example:
//
//	db, err := database.InitDB()
//	if err != nil {
//	    // Handle connection error
//	}
func InitDB() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "DATABASE_URL environment variable not set", nil)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "failed to connect to database", err)
	}

	return db, nil
}

// RunMigrations creates or updates database tables to match model definitions.
// If no models are provided, migrates all registered models. It uses GORM's
// AutoMigrate to automatically create or update database schema.
//
// Parameters:
//   - db: Database connection instance
//   - models: Optional specific models to migrate (uses registered models if empty)
//
// Returns:
//   - error: HTTPError if migration fails or no models are registered
//
// Example:
//
//	if err := database.RunMigrations(db); err != nil {
//	    // Handle migration error
//	}
func RunMigrations(db *gorm.DB, models ...interface{}) error {
	if len(models) == 0 {
		models = registeredModels
	}

	if len(models) == 0 {
		return errors.NewHTTPError(http.StatusInternalServerError, "no models registered for migration", nil)
	}

	if err := db.AutoMigrate(models...); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "failed to run automatic database migration", err)
	}

	return nil
}
