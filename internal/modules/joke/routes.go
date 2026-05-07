package joke

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	jokes := router.Group("/jokes")
	{
		jokes.GET("", handler.GetJokes)
		jokes.GET("/random", handler.GetRandomJoke)
		jokes.GET("/:id", handler.GetJokeByID)
		jokes.GET("/categories/:id", handler.GetJokesByCategoryID)
	}

	categories := router.Group("/categories")
	{
		categories.GET("", handler.GetCategories)
	}
}
