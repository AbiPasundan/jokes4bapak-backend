package routes

import (
	"context"
	"net/http"
	"time"

	"backend-jokes4bapak/internal/modules/admin"
	"backend-jokes4bapak/internal/modules/interaction"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/modules/trending"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

const readinessTimeout = 2 * time.Second

// DBPinger checks database connectivity for readiness probes.
type DBPinger interface {
	Ping(ctx context.Context) error
}

func SetupRoutes(
	r *gin.Engine,
	db DBPinger,
	jokeH *joke.Handler,
	interactionH *interaction.Handler,
	trendingH *trending.Handler,
	adminH *admin.Handler,
	jwtSecret string,
	loginRateLimiter gin.HandlerFunc,
	enableSwagger bool,
) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/ready", func(c *gin.Context) {
		if db == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unavailable",
				"database": "down",
			})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), readinessTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unavailable",
				"database": "down",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "up",
		})
	})

	if enableSwagger {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	api := r.Group("/api")
	{
		joke.RegisterRoutes(api, jokeH)
		interaction.RegisterRoutes(api, interactionH)
		trending.RegisterRoutes(api, trendingH)
		admin.RegisterRoutes(api, adminH, jwtSecret, loginRateLimiter)
	}
}
