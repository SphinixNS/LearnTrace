package database

import (
	"fmt"
	"log"

	"backend/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Connect membuka koneksi ke MySQL menggunakan GORM dan mengembalikan *gorm.DB.
func Connect(cfg *config.Config) *gorm.DB {
	// DSN (Data Source Name) untuk GORM, formatnya sama seperti driver MySQL biasa.
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal koneksi ke database: %v", err)
	}

	log.Println("Berhasil terhubung ke database MySQL dengan GORM")
	return db
}
