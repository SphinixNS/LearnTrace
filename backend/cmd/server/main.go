package main

import (
	"log"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/router"
)

func main() {
	cfg := config.Load()

	// Sekarang db bertipe *gorm.DB
	db := database.Connect(cfg)

	// Nanti db akan dioper ke repository.
	// Untuk sementara, kita bisa log untuk memastikan koneksi berhasil.
	_ = db
	r := router.New(cfg)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
