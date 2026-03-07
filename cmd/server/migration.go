package main

import (
	"os"

	"github.com/KeplorStudios/keplor-core/common/database"
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/logger"
	"github.com/KeplorStudios/keplor-core/internal/auth"
	"github.com/KeplorStudios/keplor-core/internal/email"
	"github.com/KeplorStudios/keplor-core/internal/token"
	"gorm.io/gorm"
)

// registerModelsForMigration registers all GORM models so AutoMigrate can create
// or update tables every time the server boots.
func registerModelsForMigration(log logger.Logger, db *gorm.DB) {
	database.RegisterModels(
		&auth.User{},
		&token.Token{},
		&email.OutboxEmail{},
	)
	log.Info("📋 Registered models for database migration", "models", database.GetRegisteredModels())

	if err := database.RunMigrations(db); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		log.Error("failed to run database migrations: status=%d, message=%s, error=%v", status, msg, err)
		os.Exit(1)
	}
	log.Info("✅ Database migrations completed successfully")
}
