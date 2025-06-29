package database

import (
	"net/http"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/KeplorStudios/keplor-core/common/errors"
)

var (
	// registeredModels stores models for automatic migration
	registeredModels []interface{}
)

// RegisterModels adds multiple models to the automatic migration list.
func RegisterModels(models ...interface{}) {
	registeredModels = append(registeredModels, models...)
}

// GetRegisteredModelCount returns the number of registered models.
func GetRegisteredModelCount() int {
	return len(registeredModels)
}

// InitDB establishes a PostgreSQL connection using DATABASE_URL.
// Returns an error if connection fails or DATABASE_URL is not set.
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
// If no models are provided, migrates all registered models.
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
