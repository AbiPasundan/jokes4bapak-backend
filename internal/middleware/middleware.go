package middleware

import (
	"net/http"
	"strings"

	"backend-jokes4bapak/internal/shared/auth"
	"backend-jokes4bapak/internal/shared/response"
	"github.com/gin-gonic/gin"
)

const (
	ContextKeyAdminUsername = "admin_username"
	ContextKeyAdminRole     = "admin_role"
)

func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "authorization header required")
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, http.StatusUnauthorized, "invalid authorization format")
			c.Abort()
			return
		}

		claims, err := auth.ParseJWT(secret, parts[1])
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid token")
			c.Abort()
			return
		}

		c.Set(ContextKeyAdminUsername, claims.Username)
		c.Set(ContextKeyAdminRole, claims.Role)

		c.Next()
	}
}

// MaxBodyBytes limits the size of incoming request bodies to protect against oversized payloads.
func MaxBodyBytes(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}

