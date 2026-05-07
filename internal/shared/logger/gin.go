package logger

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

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
