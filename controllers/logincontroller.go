package controllers

import (
	"net/http"
	"time"

	"go-auth/models"
	"go-auth/config"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
)

func Login(c *gin.Context) {
	var loginInput struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&loginInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error" : "Token salah",
		})
		return
	}

	var user models.User
	if err := config.DB.Where("Email = ?", loginInput.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error" : "Email atau Password salah",
		})
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginInput.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error" : "Email atau Password salah",
		})
		return
	}

	claims := jwt.MapClaims {
		"user_id" : user.Id,
		"exp" : time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(config.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error" : "Gagal membuat token baru",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message" : "Login berhasil!",
		"token" : tokenString,
	})
}