package main

import (
	"log"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/router"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg)
	// db := database.ConnectAiven(cfg)

	r := router.New(cfg, db)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
