package trending

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	trending := router.Group("/trending")
	{
		trending.GET("", handler.GetTrending)
	}
}
