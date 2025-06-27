package database

import (
	"net/http"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/KeplorStudios/keplor-core/internal/common/errors"
)

var (
	// DB is the global database handle initialized by InitDB.
	DB            *gorm.DB
	defaultModels []interface{}
)

// RegisterModels registers database models that will be migrated when
// RunMigrations is called without explicit models.
func RegisterModels(models ...interface{}) {
	defaultModels = append(defaultModels, models...)
}

// InitDB initializes the database connection using the DATABASE_URL environment variable.
// Returns a GORM DB instance or an error if the connection fails.
func InitDB() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "DATABASE_URL environment variable not set", nil)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, errors.NewHTTPError(http.StatusInternalServerError, "failed to connect to database", err)
	}
	DB = db
	return db, nil
}

// RunMigrations runs database migrations for the provided models using
// GORM's AutoMigrate. If no models are supplied, all models registered via
// RegisterModels will be migrated.
func RunMigrations(db *gorm.DB, models ...interface{}) error {
	if len(models) == 0 {
		models = defaultModels
	}
	return db.AutoMigrate(models...)
}
