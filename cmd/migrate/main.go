package main

import (
	"log"

	"github.com/KeplorStudios/keplor-core/internal/common/database"
	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("init db: %v", err)
	}
	// Register models for migration
	database.RegisterModels(&tokenport.Token{})
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("run migrations: %v", err)
	}
}
