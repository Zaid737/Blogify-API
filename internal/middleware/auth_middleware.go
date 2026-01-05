package middleware

import (
	"net/http"
	"strings"

	"gin3/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeaader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(401, gin.H{"error":"missing token"})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		c.Set("user_id", int(claims["user_id"].(float64)))

		c.Next()
	}
}