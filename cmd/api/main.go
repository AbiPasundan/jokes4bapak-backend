package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "backend-jokes4bapak/docs"
	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/database"
	"backend-jokes4bapak/internal/jobs"
	"backend-jokes4bapak/internal/modules/admin"
	"backend-jokes4bapak/internal/modules/interaction"
	"backend-jokes4bapak/internal/modules/joke"
	"backend-jokes4bapak/internal/modules/trending"
	"backend-jokes4bapak/internal/routes"
	"backend-jokes4bapak/internal/shared/logger"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// @title Jokes Bapak API
// @version 1.0
// @description This is an API for a collection of "bapak-bapak" (dad) jokes.
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.url https://github.com/mrizalr/backend-jokes4bapak
// @contact.email m.rizal.ridwan@gmail.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @host localhost:3001
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := logger.Init(os.Getenv("APP_ENV")); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Log.Fatal("failed to load config", zap.Error(err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Log.Fatal("failed to connect database", zap.Error(err))
	}
	defer pool.Close()

	// Repositories
	jokeRepo := joke.NewRepository(pool)
	interactionRepo := interaction.NewRepository(pool)
	trendingRepo := trending.NewRepository(pool)

	// Services
	jokeService := joke.NewService(jokeRepo)
	interactionService := interaction.NewService(interactionRepo, jokeRepo)
	trendingService := trending.NewService(trendingRepo)
	adminService := admin.NewService(jokeRepo, cfg)

	// Handlers
	jokeHandler := joke.NewHandler(jokeService)
	interactionHandler := interaction.NewHandler(interactionService)
	trendingHandler := trending.NewHandler(trendingService)
	adminHandler := admin.NewHandler(adminService)

	// Cron
	c := cron.New()
	c.AddFunc(cfg.CronInterval, func() {
		jobs.AggregateTrending(context.Background(), trendingRepo, interactionRepo)
	})
	c.Start()
	defer c.Stop()

	// Router
	r := gin.New()
	r.Use(logger.GinMiddleware(), gin.Recovery())

	// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	routes.SetupRoutes(r, jokeHandler, interactionHandler, trendingHandler, adminHandler, cfg.JWTSecret)

	// Start server
	go func() {
		port := cfg.Port
		if port == "" {
			port = "3001"
		}
		logger.Log.Info("server starting", zap.String("port", port))
		if err := r.Run(":" + port); err != nil {
			logger.Log.Fatal("failed to run server", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("shutting down server...")
	cancel()
}
