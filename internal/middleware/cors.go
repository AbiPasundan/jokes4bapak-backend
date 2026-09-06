package middleware

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func parseCSVEnv(raw string) []string {
	var result []string
	for _, part := range strings.Split(raw, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// SetupCORS returns a CORS middleware based on environment configuration.
func SetupCORS() gin.HandlerFunc {
	config := cors.DefaultConfig()
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	isProd := appEnv == "production"

	origins := parseCSVEnv(os.Getenv("ALLOWED_ORIGINS"))
	hasWildcard := false
	filteredOrigins := make([]string, 0, len(origins))
	for _, o := range origins {
		if o == "*" {
			hasWildcard = true
			continue
		}
		filteredOrigins = append(filteredOrigins, o)
	}

	if isProd {
		// In production, never allow wildcard origins.
		config.AllowAllOrigins = false
		if len(filteredOrigins) > 0 {
			config.AllowOrigins = filteredOrigins
			config.AllowCredentials = true
		} else {
			// Deny all cross-origin requests by default when ALLOWED_ORIGINS is not configured.
			config.AllowOriginFunc = func(origin string) bool { return false }
			config.AllowCredentials = false
		}
	} else {
		if len(filteredOrigins) > 0 && !hasWildcard {
			config.AllowOrigins = filteredOrigins
			config.AllowCredentials = true
		} else {
			// In development without explicit origins, allow all origins without credentials
			// (AllowAllOrigins + AllowCredentials is invalid per CORS spec).
			config.AllowAllOrigins = true
			config.AllowCredentials = false
		}
	}

	allowedMethods := parseCSVEnv(os.Getenv("ALLOWED_METHODS"))
	if len(allowedMethods) > 0 {
		config.AllowMethods = allowedMethods
	} else {
		config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	}

	allowedHeaders := parseCSVEnv(os.Getenv("ALLOWED_HEADERS"))
	if len(allowedHeaders) > 0 {
		config.AllowHeaders = allowedHeaders
	} else {
		config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept", "X-Requested-With"}
	}

	return cors.New(config)
}
