package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend-jokes4bapak/docs"
	"backend-jokes4bapak/internal/config"
	"backend-jokes4bapak/internal/database"
	"backend-jokes4bapak/internal/jobs"
	"backend-jokes4bapak/internal/middleware"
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
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := logger.Init(appEnv); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Log.Fatal("failed to load config", zap.Error(err))
	}
	if len(cfg.JWTSecret) < config.MinProductionJWTSecretLength {
		logger.Log.Warn("JWT_SECRET is shorter than recommended minimum length",
			zap.Int("min_length", config.MinProductionJWTSecretLength),
		)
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
	adminRepo := admin.NewRepository(pool)

	// Services
	jokeService := joke.NewService(jokeRepo)
	interactionService := interaction.NewService(interactionRepo, jokeRepo)
	trendingService := trending.NewService(trendingRepo)
	adminService := admin.NewService(adminRepo, jokeRepo, cfg)

	// Handlers
	jokeHandler := joke.NewHandler(jokeService)
	interactionHandler := interaction.NewHandler(interactionService)
	trendingHandler := trending.NewHandler(trendingService)
	adminHandler := admin.NewHandler(adminService)

	// Cron
	c := cron.New()
	if _, err := c.AddFunc(cfg.CronInterval, func() {
		jobs.AggregateTrending(ctx, trendingRepo, interactionRepo)
	}); err != nil {
		logger.Log.Fatal("failed to register cron job", zap.Error(err))
	}
	c.Start()

	// Router
	r := gin.New()
	
	_ = r.SetTrustedProxies(nil) // Disable trusted proxies by default for security

	// Middleware Ordering:
	// 1. Recovery
	// 2. Security headers
	// 3. CORS
	// 4. Rate limiting
	// 5. Logger
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.SetupCORS())
	r.Use(middleware.RateLimiterWithContext(ctx))
	r.Use(logger.GinMiddleware())

	// Dynamic Swagger Configuration
	host := os.Getenv("APP_HOST")
	port := cfg.Port
	if port == "" {
		port = "3001"
	}
	if host == "" {
		host = "localhost"
	}

	if appEnv == "production" {
		docs.SwaggerInfo.Host = host // In production, omit port if using 443/80
		docs.SwaggerInfo.Schemes = []string{"https"}
	} else {
		docs.SwaggerInfo.Host = host + ":" + port
		docs.SwaggerInfo.Schemes = []string{"http"}
	}

	// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	loginRateLimiter := middleware.LoginRateLimiterWithContext(ctx)
	routes.SetupRoutes(r, pool, jokeHandler, interactionHandler, trendingHandler, adminHandler, cfg.JWTSecret, loginRateLimiter, appEnv != "production")

	// Start server
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		logger.Log.Info("server starting", zap.String("port", port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("failed to run server", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("shutting down server...")
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(ctxShutdown); err != nil {
		logger.Log.Fatal("server forced to shutdown", zap.Error(err))
	}
	cancel()

	cronCtx := c.Stop()
	<-cronCtx.Done()
}
