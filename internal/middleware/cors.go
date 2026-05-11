package middleware

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupCORS returns a CORS middleware based on environment configuration
func SetupCORS() gin.HandlerFunc {
	config := cors.DefaultConfig()

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	if allowedOrigins != "" {
		config.AllowOrigins = strings.Split(allowedOrigins, ",")
	} else {
		// Sensible defaults for local development
		config.AllowAllOrigins = true
	}

	// In production, NEVER allow wildcard
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "production" {
		config.AllowAllOrigins = false
		if allowedOrigins == "" {
			// If missing in production, deny by default or use strict subset
			config.AllowOrigins = []string{"https://yourproductiondomain.com"} 
		}
	}

	allowedMethods := os.Getenv("ALLOWED_METHODS")
	if allowedMethods != "" {
		config.AllowMethods = strings.Split(allowedMethods, ",")
	} else {
		config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	}

	allowedHeaders := os.Getenv("ALLOWED_HEADERS")
	if allowedHeaders != "" {
		config.AllowHeaders = strings.Split(allowedHeaders, ",")
	} else {
		config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept", "X-Requested-With"}
	}

	config.AllowCredentials = true

	return cors.New(config)
}
