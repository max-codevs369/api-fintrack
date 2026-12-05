package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"go-auth/config"
	"go-auth/models"

	"gorm.io/gorm"
)

func copyTable[T any](src, dst *gorm.DB, name string) {
	var rows []T
	if err := src.Find(&rows).Error; err != nil {
		log.Fatalf("Gagal membaca %s: %v", name, err)
	}
	if len(rows) > 0 {
		if err := dst.Select("*").CreateInBatches(rows, 200).Error; err != nil {
			log.Fatalf("Gagal menyalin %s: %v", name, err)
		}
	}
	fmt.Printf("%-20s %d baris\n", name, len(rows))
}

func main() {
	from := flag.String("from", "auth.db", "database SQLite sumber")
	flag.Parse()
	config.LoadEnv(".env")
	target := config.Env("DATABASE_URL", "")
	if !strings.HasPrefix(target, "postgres") {
		log.Fatal("Isi DATABASE_URL (PostgreSQL Neon) di file .env terlebih dahulu.")
	}
	src, err := config.Open(*from)
	if err != nil {
		log.Fatal(err)
	}
	if err := config.Migrate(src); err != nil {
		log.Fatal(err)
	}
	dst, err := config.Open(target)
	if err != nil {
		log.Fatal("Gagal konek ke PostgreSQL: ", err)
	}
	if err := config.Migrate(dst); err != nil {
		log.Fatal(err)
	}
	var existing int64
	dst.Model(&models.User{}).Count(&existing)
	if existing > 0 {
		log.Fatalf("Database tujuan sudah berisi %d pengguna. Pemindahan dibatalkan supaya data tidak dobel.", existing)
	}

	err = dst.Transaction(func(tx *gorm.DB) error {
		copyTable[models.User](src, tx, "users")
		copyTable[models.Wallet](src, tx, "wallets")
		copyTable[models.Transaction](src, tx, "transactions")
		copyTable[models.Budget](src, tx, "budgets")
		copyTable[models.Recurring](src, tx, "recurrings")
		copyTable[models.Goal](src, tx, "goals")
		copyTable[models.PushSubscription](src, tx, "push_subscriptions")
		copyTable[models.Notification](src, tx, "notifications")
		copyTable[models.Setting](src, tx, "settings")
		for _, t := range []string{"users", "wallets", "transactions", "budgets", "recurrings", "goals", "push_subscriptions", "notifications"} {
			if err := tx.Exec(fmt.Sprintf("SELECT setval(pg_get_serial_sequence('%s', 'id'), COALESCE((SELECT MAX(id) FROM %s), 0) + 1, false)", t, t)).Error; err != nil {
				return err
			}
		}
		save := func(key, value string) error {
			if value == "" {
				return nil
			}
			return tx.Save(&models.Setting{Key: key, Value: value}).Error
		}
		if b, err := os.ReadFile(config.Env("JWT_SECRET_FILE", ".jwt_secret")); err == nil {
			var n int64
			tx.Model(&models.Setting{}).Where("key = ?", "jwt_secret").Count(&n)
			if n == 0 {
				if err := save("jwt_secret", strings.TrimSpace(string(b))); err != nil {
					return err
				}
			}
		}
		for key, env := range map[string]string{"smtp_user": "SMTP_USER", "smtp_pass": "SMTP_PASS", "mail_from": "MAIL_FROM"} {
			if err := save(key, config.Env(env, "")); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal("Pemindahan gagal, tidak ada data yang tersimpan: ", err)
	}
	fmt.Println("Selesai. Semua data sudah ada di PostgreSQL.")
}
