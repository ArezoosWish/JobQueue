package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"smart-job-queue/config"
	"smart-job-queue/pkg/database/connections"
	"smart-job-queue/pkg/database/repositories"
	"smart-job-queue/pkg/logger"
	"smart-job-queue/pkg/messaging/nats"
	"smart-job-queue/services/job-api/handlers"
	"smart-job-queue/services/job-api/middleware"
)

func main() {
	// Load configuration first
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	// Initialize logger
	log, err := logger.NewProductionLogger("job-api", "1.0.0", cfg.Environment)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer log.Sync()

	log.Info("Starting Job API Service...")

	// Set Gin mode based on environment
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Get the underlying zap.Logger
	zapLogger := log.Logger

	// Initialize database connection
	dbConn, err := connections.NewPostgresConnection(&cfg.Database, zapLogger)
	if err != nil {
		log.Fatal("Failed to connect to database", logger.NewField("error", err.Error()))
	}
	defer dbConn.Close()

	// Initialize NATS connection
	natsConn, err := nats.NewConnection(&cfg.NATS, zapLogger)
	if err != nil {
		log.Fatal("Failed to connect to NATS", logger.NewField("error", err.Error()))
	}
	defer natsConn.Close()

	// Initialize repositories
	jobRepo := repositories.NewJobRepository(dbConn, zapLogger)

	// Initialize handlers
	jobHandler := handlers.NewJobHandler(jobRepo, natsConn, zapLogger)

	// Create Gin router
	router := gin.New()

	// Add middleware
	router.Use(middleware.Logger(zapLogger))
	router.Use(middleware.CORS())
	router.Use(middleware.Recovery(zapLogger))
	router.Use(middleware.RateLimit(cfg.Server.Port))

	// Health check endpoints
	router.GET("/health", handlers.HealthCheck)
	router.GET("/ready", handlers.ReadyCheck(dbConn, natsConn))

	// API routes
	api := router.Group("/api/v1")
	{
		// Job management endpoints
		jobs := api.Group("/jobs")
		{
			jobs.POST("", jobHandler.CreateJob)
			jobs.GET("", jobHandler.ListJobs)
			jobs.GET("/:id", jobHandler.GetJob)
			jobs.DELETE("/:id", jobHandler.CancelJob)
			jobs.PUT("/:id", jobHandler.UpdateJob)
		}

		// System endpoints
		api.GET("/stats", jobHandler.GetStats)
		api.GET("/metrics", jobHandler.GetMetrics)
	}

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in a goroutine
	go func() {
		log.Info("Starting HTTP server", logger.NewField("port", cfg.Server.Port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", logger.NewField("error", err.Error()))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", logger.NewField("error", err.Error()))
	}

	log.Info("Server exited")
}
