package controllers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"go-auth/config"
	"go-auth/models"
	"go-auth/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
}

func issueToken(u models.User) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"uid": u.Id,
		"v":   u.TokenVersion,
		"exp": time.Now().Add(30 * 24 * time.Hour).Unix(),
	}).SignedString(config.JWTSecret)
}

func normalizeEmail(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || len(s) > 120 {
		return "", false
	}
	return s, true
}

func Register(c *gin.Context) {
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	name := clean(in.Name, 60)
	email, ok := normalizeEmail(in.Email)
	switch {
	case name == "":
		fail(c, http.StatusBadRequest, "Nama wajib diisi.")
		return
	case !ok:
		fail(c, http.StatusBadRequest, "Format email tidak valid.")
		return
	case len(in.Password) < 8 || len(in.Password) > 72:
		fail(c, http.StatusBadRequest, "Kata sandi minimal 8 karakter.")
		return
	}
	var exists int64
	config.DB.Model(&models.User{}).Where("LOWER(email) = ?", email).Count(&exists)
	if exists > 0 {
		fail(c, http.StatusConflict, "Email sudah terdaftar. Silakan masuk.")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, http.StatusInternalServerError, "Gagal memproses kata sandi.")
		return
	}
	user := models.User{Name: name, Email: email, Password: string(hash)}
	if err := config.DB.Create(&user).Error; err != nil {
		fail(c, http.StatusConflict, "Email sudah terdaftar. Silakan masuk.")
		return
	}
	config.DB.Create(&models.Wallet{UserId: user.Id, Name: "Dompet Tunai", Type: "cash", Color: "#10b981"})
	token, _ := issueToken(user)
	c.JSON(http.StatusCreated, gin.H{"message": "Akun berhasil dibuat.", "token": token, "user": user})
}

func Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	var user models.User
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if config.DB.Where("LOWER(email) = ?", email).First(&user).Error != nil ||
		bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Password)) != nil {
		fail(c, http.StatusUnauthorized, "Email atau kata sandi salah.")
		return
	}
	token, err := issueToken(user)
	if err != nil {
		fail(c, http.StatusInternalServerError, "Gagal membuat sesi.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil masuk.", "token": token, "user": user})
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func ForgotPassword(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
	}
	msg := gin.H{"message": "Jika email terdaftar, link atur ulang sudah dikirim. Cek juga folder spam."}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Format email tidak valid.")
		return
	}
	var user models.User
	if config.DB.Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(in.Email))).First(&user).Error != nil {
		c.JSON(http.StatusOK, msg)
		return
	}
	buf := make([]byte, 32)
	rand.Read(buf)
	token := hex.EncodeToString(buf)
	config.DB.Model(&user).Updates(map[string]any{"reset_token": hashToken(token), "reset_token_expiry": time.Now().Add(15 * time.Minute)})
	link := config.FrontendURL() + "/reset-password?token=" + token
	go func() {
		if err := services.SendResetEmail(user.Email, user.Name, link); err != nil {
			log.Println("Gagal kirim email reset:", err)
		}
	}()
	c.JSON(http.StatusOK, msg)
}

func ResetPassword(c *gin.Context) {
	var in struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Token == "" {
		fail(c, http.StatusBadRequest, "Data tidak lengkap.")
		return
	}
	if len(in.NewPassword) < 8 || len(in.NewPassword) > 72 {
		fail(c, http.StatusBadRequest, "Kata sandi minimal 8 karakter.")
		return
	}
	var user models.User
	if config.DB.Where("reset_token = ? AND reset_token_expiry > ?", hashToken(in.Token), time.Now()).First(&user).Error != nil {
		fail(c, http.StatusBadRequest, "Link sudah tidak berlaku. Minta link baru.")
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	config.DB.Model(&user).Updates(map[string]any{"password": string(hash), "reset_token": "", "reset_token_expiry": time.Time{}, "token_version": user.TokenVersion + 1})
	c.JSON(http.StatusOK, gin.H{"message": "Kata sandi berhasil diubah. Silakan masuk."})
}

func Me(c *gin.Context) {
	user := currentUser(c)
	var subs int64
	config.DB.Model(&models.PushSubscription{}).Where("user_id = ?", user.Id).Count(&subs)
	c.JSON(http.StatusOK, gin.H{"user": user, "push_devices": subs})
}

func UpdateMe(c *gin.Context) {
	var in struct {
		Name            *string `json:"name"`
		ReminderEnabled *bool   `json:"reminder_enabled"`
		ReminderHour    *int    `json:"reminder_hour"`
		WeeklyRecap     *bool   `json:"weekly_recap"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	updates := map[string]any{}
	if in.Name != nil {
		name := clean(*in.Name, 60)
		if name == "" {
			fail(c, http.StatusBadRequest, "Nama wajib diisi.")
			return
		}
		updates["name"] = name
	}
	if in.ReminderEnabled != nil {
		updates["reminder_enabled"] = *in.ReminderEnabled
	}
	if in.ReminderHour != nil {
		if *in.ReminderHour < 0 || *in.ReminderHour > 23 {
			fail(c, http.StatusBadRequest, "Jam pengingat tidak valid.")
			return
		}
		updates["reminder_hour"] = *in.ReminderHour
		updates["last_daily_reminder"] = ""
	}
	if in.WeeklyRecap != nil {
		updates["weekly_recap"] = *in.WeeklyRecap
	}
	var user models.User
	config.DB.First(&user, uid(c))
	if len(updates) > 0 {
		config.DB.Model(&user).Updates(updates)
		config.DB.First(&user, uid(c))
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func ChangePassword(c *gin.Context) {
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, http.StatusBadRequest, "Data tidak valid.")
		return
	}
	user := currentUser(c)
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Current)) != nil {
		fail(c, http.StatusBadRequest, "Kata sandi lama salah.")
		return
	}
	if len(in.New) < 8 || len(in.New) > 72 {
		fail(c, http.StatusBadRequest, "Kata sandi baru minimal 8 karakter.")
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(in.New), bcrypt.DefaultCost)
	user.TokenVersion++
	config.DB.Model(&user).Updates(map[string]any{"password": string(hash), "token_version": user.TokenVersion})
	token, _ := issueToken(user)
	c.JSON(http.StatusOK, gin.H{"message": "Kata sandi diperbarui. Perangkat lain otomatis keluar.", "token": token})
}

func DeleteMe(c *gin.Context) {
	var in struct {
		Password string `json:"password"`
	}
	c.ShouldBindJSON(&in)
	user := currentUser(c)
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Password)) != nil {
		fail(c, http.StatusBadRequest, "Kata sandi salah.")
		return
	}
	config.DB.Transaction(func(tx *gorm.DB) error {
		for _, m := range []any{&models.Transaction{}, &models.Wallet{}, &models.Budget{}, &models.Recurring{}, &models.Goal{}, &models.PushSubscription{}, &models.Notification{}} {
			if err := tx.Where("user_id = ?", user.Id).Delete(m).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&user).Error
	})
	c.JSON(http.StatusOK, gin.H{"message": "Akun dan seluruh data sudah dihapus."})
}
