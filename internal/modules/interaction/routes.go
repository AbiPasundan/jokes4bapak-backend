package interaction

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	interactions := router.Group("/interactions")
	{
		interactions.POST("", handler.AddInteraction)
	}
}
