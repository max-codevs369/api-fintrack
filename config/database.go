package config

import (
	"log"
	"strings"
	"time"

	"go-auth/models"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Open(target string) (*gorm.DB, error) {
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	if strings.HasPrefix(target, "postgres://") || strings.HasPrefix(target, "postgresql://") {
		db, err := gorm.Open(postgres.Open(target), cfg)
		if err != nil {
			return nil, err
		}
		sqlDB, err := db.DB()
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(5)
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetConnMaxIdleTime(4 * time.Minute)
		return db, nil
	}
	db, err := gorm.Open(sqlite.Open(target+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"), cfg)
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	return db, nil
}

func Migrate(db *gorm.DB) error {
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
		return err
	}
	db.Exec("UPDATE transactions SET transfer_id = '' WHERE transfer_id IS NULL")
	db.Exec("UPDATE users SET email = LOWER(TRIM(email)) WHERE email <> LOWER(TRIM(email)) AND NOT EXISTS (SELECT 1 FROM users u2 WHERE u2.email = LOWER(TRIM(users.email)) AND u2.id <> users.id)")
	return nil
}

func ConnectDatabase(target string) {
	db, err := Open(target)
	if err != nil {
		log.Fatal("Gagal koneksi ke database: ", err)
	}
	if err := Migrate(db); err != nil {
		log.Fatal("Gagal migrasi database: ", err)
	}
	DB = db
}

func DatabaseTarget() string {
	if url := Env("DATABASE_URL", ""); url != "" {
		return url
	}
	return Env("DB_PATH", "auth.db")
}

func Setting(key string) string {
	var s models.Setting
	if DB == nil || DB.First(&s, "key = ?", key).Error != nil {
		return ""
	}
	return s.Value
}

func SaveSetting(key, value string) {
	DB.Save(&models.Setting{Key: key, Value: value})
}
