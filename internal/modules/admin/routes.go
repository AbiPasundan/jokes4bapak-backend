package admin

import (
	"backend-jokes4bapak/internal/middleware"
	"github.com/gin-gonic/gin"
)

const maxAdminBodyBytes int64 = 64 * 1024 // 64 KB

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtSecret string, loginRateLimiter gin.HandlerFunc) {
	admin := router.Group("/admin")
	admin.Use(middleware.MaxBodyBytes(maxAdminBodyBytes))

	if loginRateLimiter != nil {
		admin.POST("/login", loginRateLimiter, handler.Login)
	} else {
		admin.POST("/login", handler.Login)
	}

	// Protected routes
	protected := admin.Group("/")
	protected.Use(middleware.JWTAuth(jwtSecret))
	{
		protected.GET("/me", handler.Me)
		protected.POST("/jokes", handler.CreateJoke)
		protected.PUT("/jokes/:id", handler.UpdateJoke)
		protected.DELETE("/jokes/:id", handler.DeleteJoke)
	}
}
