package admin

import (
	"backend-jokes4bapak/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtSecret string) {
	admin := router.Group("/admin")

	admin.POST("/login", handler.Login)

	// Protected routes
	protected := admin.Group("/")
	protected.Use(middleware.JWTAuth(jwtSecret))
	{
		protected.POST("/jokes", handler.CreateJoke)
		protected.PUT("/jokes/:id", handler.UpdateJoke)
		protected.DELETE("/jokes/:id", handler.DeleteJoke)
	}
}
