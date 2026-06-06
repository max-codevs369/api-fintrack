package controllers

import (
	"net/http"

	"go-auth/models"
	"go-auth/config"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	var userInput struct {
		Name string `json:"name"`
		Email string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error" : "Format tidak valid",
		})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userInput.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error" : "Gagal mengenkripsi password",
		})
		return
	}

	user := models.User {
		Name : userInput.Name,
		Email : userInput.Email,
		Password : string(hashedPassword),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error" : "Email tersebut sudah digunakan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message" : "Registrasi berhasil!",
	})
}