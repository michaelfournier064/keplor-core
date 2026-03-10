package appsetup

import (
	"fmt"

	"github.com/KeplorStudios/keplor-core/common/database"
	"github.com/KeplorStudios/keplor-core/common/logger"
	"github.com/KeplorStudios/keplor-core/internal/auth"
	"github.com/KeplorStudios/keplor-core/internal/email"
	"github.com/KeplorStudios/keplor-core/internal/token"
	"gorm.io/gorm"
)

// MigrationModels returns the application models managed by database migrations.
func MigrationModels() []interface{} {
	return []interface{}{
		&auth.User{},
		&token.Token{},
		&email.OutboxEmail{},
	}
}

// RunMigrations applies the application's database migrations.
func RunMigrations(log logger.Logger, db *gorm.DB) error {
	models := MigrationModels()
	log.Info("📋 Registered models for database migration", "models", modelNames(models))

	if err := database.RunMigrations(db, models...); err != nil {
		return err
	}

	log.Info("✅ Database migrations completed successfully")
	return nil
}

func modelNames(models []interface{}) []string {
	names := make([]string, len(models))
	for i, model := range models {
		names[i] = fmt.Sprintf("%T", model)
	}
	return names
}
