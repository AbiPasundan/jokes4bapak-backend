package logger

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var sensitiveHeaders = map[string]bool{
	"authorization": true,
	"cookie":        true,
	"set-cookie":    true,
	"x-api-key":     true,
}

// sanitizeHeaders redacts sensitive information from headers
func sanitizeHeaders(headers http.Header) map[string]interface{} {
	sanitized := make(map[string]interface{})
	for k, v := range headers {
		lowerKey := strings.ToLower(k)
		if sensitiveHeaders[lowerKey] {
			sanitized[k] = "[REDACTED]"
		} else {
			if len(v) > 0 {
				sanitized[k] = v[0] // Simplify header values
			}
		}
	}
	return sanitized
}

// GinMiddleware creates a gin.HandlerFunc that logs HTTP requests using zap.
func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		fields := []zap.Field{
			zap.Int("status", status),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.Duration("latency", latency),
			zap.Any("headers", sanitizeHeaders(c.Request.Header)),
		}

		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("errors", c.Errors.String()))
			Log.Error("HTTP request failed", fields...)
			return
		}

		if status >= 500 {
			Log.Error("HTTP request server error", fields...)
		} else if status >= 400 {
			Log.Warn("HTTP request client error", fields...)
		} else {
			Log.Info("HTTP request success", fields...)
		}
	}
}
