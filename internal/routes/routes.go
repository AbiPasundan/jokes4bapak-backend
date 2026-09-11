package routes

import (
	"backend-jokes4bapak/internal/modules/admin"
	"backend-jokes4bapak/internal/modules/interaction"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/modules/trending"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(
	r *gin.Engine,
	jokeH *joke.Handler,
	interactionH *interaction.Handler,
	trendingH *trending.Handler,
	adminH *admin.Handler,
	jwtSecret string,
	loginRateLimiter gin.HandlerFunc,
	enableSwagger bool,
) {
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
