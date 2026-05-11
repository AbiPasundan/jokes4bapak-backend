package middleware

import (
	"os"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders sets secure HTTP headers for the application
func SecurityHeaders() gin.HandlerFunc {
	appEnv := os.Getenv("APP_ENV")
	isProd := appEnv == "production"

	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Header("X-XSS-Protection", "1; mode=block")

		// Strict-Transport-Security (HSTS) only in production
		if isProd {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		}

		c.Next()
	}
}
