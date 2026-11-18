package database

import (
	"fmt"
	"log"

	"backend/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ConnectLocal digunakan khusus untuk pengembangan di komputer lokal
func Connect(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal koneksi ke MySQL Lokal: %v", err)
	}

	log.Println("Berhasil terhubung ke database MySQL Lokal")
	return db
}

// ConnectAiven digunakan khusus untuk deployment di Render (menuju Aiven dengan SSL)
func ConnectAiven(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&tls=skip-verify",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal koneksi ke MySQL Aiven (Render): %v", err)
	}

	log.Println("Berhasil terhubung ke database Aiven (Render)")
	return db
}
