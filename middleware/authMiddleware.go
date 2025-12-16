package middleware

import (
	"net/http"

	"finance/services"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil token dari cookie
		token, err := c.Cookie("token")
		if err != nil || token == "" {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Validasi token
		claims, msg := services.ValidateToken(token)
		if msg != "" {
			// Token invalid atau expired
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Simpan data user ke context
		c.Set("email", claims.Email)
		c.Set("user_type", claims.UserType)
		c.Set("user_id", claims.UserID)

		c.Next()
	}
}
