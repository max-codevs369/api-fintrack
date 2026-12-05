package config

import (
	"log"

	"go-auth/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase(path string) {
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatal("Gagal koneksi ke database: ", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Gagal membuka database: ", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(
		&models.User{},
		&models.Wallet{},
		&models.Transaction{},
		&models.Budget{},
		&models.Recurring{},
		&models.Goal{},
		&models.PushSubscription{},
		&models.Notification{},
		&models.Setting{},
	); err != nil {
		log.Fatal("Gagal migrasi database: ", err)
	}
	db.Exec("UPDATE transactions SET transfer_id = '' WHERE transfer_id IS NULL")
	db.Exec("UPDATE users SET email = LOWER(TRIM(email)) WHERE email <> LOWER(TRIM(email)) AND NOT EXISTS (SELECT 1 FROM users u2 WHERE u2.email = LOWER(TRIM(users.email)) AND u2.id <> users.id)")
	DB = db
}
