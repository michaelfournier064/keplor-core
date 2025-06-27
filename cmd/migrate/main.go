package main

import (
	"log"

	common "github.com/KeplorStudios/keplor-core/internal/common"
	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
)

func main() {
	db, err := common.InitDB()
	if err != nil {
		log.Fatalf("init db: %v", err)
	}
	// Register models for migration
	common.RegisterModels(&tokenport.Token{})
	if err := common.RunMigrations(db); err != nil {
		log.Fatalf("run migrations: %v", err)
	}
}
