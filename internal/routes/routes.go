package routes

import (
	"backend-jokes4bapak/internal/middleware"
	"backend-jokes4bapak/internal/modules/admin"
	"backend-jokes4bapak/internal/modules/interaction"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/modules/trending"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	jokeH *joke.Handler,
	interactionH *interaction.Handler,
	trendingH *trending.Handler,
	adminH *admin.Handler,
	jwtSecret string,
) {
	r.Use(middleware.CORS())

	api := r.Group("/api/v1")
	{
		joke.RegisterRoutes(api, jokeH)
		interaction.RegisterRoutes(api, interactionH)
		trending.RegisterRoutes(api, trendingH)
		admin.RegisterRoutes(api, adminH, jwtSecret)
	}
}
