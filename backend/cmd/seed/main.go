package main

import (
	"log"

	"github.com/rankpulse/backend/internal/infra/config"
	"github.com/rankpulse/backend/internal/infra/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	db, err := database.New(cfg.Database.URL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	log.Println("Database seeding complete. Add your seed data here.")
}
