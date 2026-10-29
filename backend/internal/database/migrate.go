package database

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"

	appconfig "backend/internal/config"
	"backend/internal/seeder"
	_ "backend/migrations"

	migrateconfig "github.com/laijunbin/go-migrate/config"
	migrateinterfaces "github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
	"gorm.io/gorm"
)

// Configure menyiapkan config global yang dipakai library go-migrate.
func Configure(cfg *appconfig.Config) error {
	port, err := strconv.Atoi(cfg.DBPort)
	if err != nil {
		return fmt.Errorf("DB_PORT tidak valid: %w", err)
	}

	migrateconfig.Config = migrateconfig.DatabaseConfig{
		Host:     cfg.DBHost,
		Port:     port,
		Username: cfg.DBUser,
		Password: cfg.DBPassword,
		Dbname:   cfg.DBName,
	}
	migrateconfig.Driver = "mysql"
	migrateconfig.Migrator = mysql.InitMigrator()
	return nil
}

// ErrFreshNotAllowed dikembalikan saat `migrate fresh` dijalankan di luar
// lingkungan development tanpa penanda --force.
var ErrFreshNotAllowed = errors.New("migrate fresh hanya boleh dijalankan saat APP_ENV=development, atau sengaja memakai --force")

// GuardFresh memeriksa apakah `migrate fresh` boleh dijalankan. Fresh menghapus
// seluruh tabel, jadi perintah itu harus disengaja di luar development.
func GuardFresh(appEnv string, force bool) error {
	if appEnv == "development" || force {
		return nil
	}
	return ErrFreshNotAllowed
}

// Fresh menghapus semua tabel, menjalankan ulang seluruh migrasi, lalu seed.
func Fresh(cfg *appconfig.Config, force bool) error {
	if err := GuardFresh(cfg.AppEnv, force); err != nil {
		return err
	}

	if err := Configure(cfg); err != nil {
		return err
	}

	db := Connect(cfg)
	if err := dropAllTables(db); err != nil {
		return err
	}

	if err := migrateconfig.Migrator.CreateTable(); err != nil {
		return err
	}

	for _, migration := range migrateconfig.Migrations {
		if err := runUp(migration); err != nil {
			return err
		}
		if err := migrateconfig.Migrator.WriteRecord(reflect.TypeOf(migration).String(), 1); err != nil {
			return err
		}
	}

	return seeder.Run(db)
}

// Seed mengisi data awal tanpa menghapus tabel.
func Seed(cfg *appconfig.Config) error {
	return seeder.Run(Connect(cfg))
}

func runUp(migration migrateinterfaces.Migration) error {
	err := migration.Up()
	if err == nil {
		return nil
	}
	// Schema.Create mengembalikan Seeder yang juga mengimplementasikan error.
	if s, ok := err.(migrateinterfaces.Seeder); ok {
		if s.Error() != "" {
			return err
		}
		return nil
	}
	return err
}

func dropAllTables(db *gorm.DB) error {
	tables, err := db.Migrator().GetTables()
	if err != nil {
		return err
	}
	if len(tables) == 0 {
		return nil
	}

	// Satu koneksi agar SET FOREIGN_KEY_CHECKS berlaku untuk semua DROP.
	return db.Connection(func(tx *gorm.DB) error {
		if err := tx.Exec("SET FOREIGN_KEY_CHECKS = 0").Error; err != nil {
			return err
		}

		var dropErr error
		for _, table := range tables {
			if err := tx.Exec(fmt.Sprintf("DROP TABLE IF EXISTS `%s`", table)).Error; err != nil {
				dropErr = err
				break
			}
		}

		if err := tx.Exec("SET FOREIGN_KEY_CHECKS = 1").Error; err != nil && dropErr == nil {
			dropErr = err
		}
		return dropErr
	})
}
