package middlewares

import (
	"net/http"
	"strings"

	"go-auth/config"
	"go-auth/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := strings.TrimSpace(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer"))
		if raw == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Silakan masuk terlebih dahulu."})
			return
		}
		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
			return config.JWTSecret, nil
		}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sesi berakhir. Silakan masuk lagi."})
			return
		}
		id, ok := claims["uid"].(float64)
		version, _ := claims["v"].(float64)
		var user models.User
		if !ok || id <= 0 || config.DB.First(&user, uint(id)).Error != nil || user.TokenVersion != int(version) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sesi berakhir. Silakan masuk lagi."})
			return
		}
		c.Set("uid", user.Id)
		c.Set("user", user)
		c.Next()
	}
}
