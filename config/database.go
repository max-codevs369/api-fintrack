package config

import (
	"log"

	"go-auth/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB
var JWTSecret = []byte("KODE_RAHASIA_123")

func ConnectDatabase() {
	var err error

	DB, err = gorm.Open(sqlite.Open("auth.db"), &gorm.Config{})

	if err != nil {
		log.Fatal("Gagal koneksi ke database: ", err)
	}

	err = DB.AutoMigrate(&models.User{}, &models.Transaction{})

	if err != nil {
		log.Fatal("Gagal migrasi database:", err)
	}
}
