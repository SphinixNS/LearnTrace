package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config menyimpan semua konfigurasi aplikasi.
type Config struct {
	AppPort string
	AppEnv  string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret      string
	AllowedOrigins string

	// AppEncryptionKey dipakai mengenkripsi data rahasia yang disimpan di
	// database, misalnya API key penyedia AI (BE-19). Kosong berarti data
	// rahasia disimpan apa adanya; API tetap tidak pernah mengembalikannya.
	AppEncryptionKey string
}

// Load memuat konfigurasi dari file .env (kalau ada) dan environment variable.
func Load() *Config {
	// Coba load .env. Kalau file tidak ada (misal di production),
	// tidak apa-apa — biarkan environment variable yang dipakai.
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env tidak ditemukan, menggunakan environment variable")
	}

	return &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		AppEnv:  getEnv("APP_ENV", "development"),

		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "db_learntrace"),

		JWTSecret:      getEnv("JWT_SECRET", "learntrace-secret-key-change-in-prod"),
		AllowedOrigins: getEnv("ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:3000"),

		AppEncryptionKey: getEnv("APP_ENCRYPTION_KEY", ""),
	}
}

// getEnv mengambil nilai environment variable, dengan fallback default.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
