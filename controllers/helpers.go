package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go-auth/config"
	"go-auth/models"

	"github.com/gin-gonic/gin"
)

func uid(c *gin.Context) uint {
	return c.GetUint("uid")
}

func currentUser(c *gin.Context) models.User {
	u, _ := c.Get("user")
	user, _ := u.(models.User)
	return user
}

func fail(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

func paramID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		fail(c, http.StatusNotFound, "Data tidak ditemukan.")
		return 0, false
	}
	return uint(id), true
}

func clean(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

func parseDate(s string) (time.Time, bool) {
	if len(s) >= 10 {
		s = s[:10]
	}
	d, err := time.Parse("2006-01-02", s)
	if err != nil || d.Year() < 1990 || d.After(time.Now().AddDate(5, 0, 0)) {
		return time.Time{}, false
	}
	return d, true
}

func validAmount(v float64) bool {
	return v > 0 && v < 1e13
}

func ownWallet(userId uint, id *uint) bool {
	if id == nil {
		return true
	}
	var n int64
	config.DB.Model(&models.Wallet{}).Where("id = ? AND user_id = ?", *id, userId).Count(&n)
	return n > 0
}

func validType(t string) bool {
	return t == "pemasukan" || t == "pengeluaran"
}
