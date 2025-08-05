package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"smart-job-queue/config"
	"smart-job-queue/pkg/database/connections"
	"smart-job-queue/pkg/database/repositories"
	"smart-job-queue/pkg/logger"
	"smart-job-queue/pkg/messaging/nats"
	"smart-job-queue/services/job-worker/health"
	"smart-job-queue/services/job-worker/pool"
)

func main() {
	// Load configuration first
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	// Initialize logger
	log, err := logger.NewProductionLogger("job-worker", "1.0.0", cfg.Environment)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer log.Sync()

	log.Info("Starting Job Worker Service...")

	// Set Gin mode based on environment
	if cfg.IsProduction() {
		log.Info("Running in production mode")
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

	// Initialize worker pool
	workerPool := pool.NewWorkerPool(&cfg.Worker, jobRepo, natsConn, zapLogger)

	// Initialize health monitor
	healthMonitor := health.NewHealthMonitor(workerPool, dbConn, natsConn, zapLogger)

	// Start health monitoring
	go healthMonitor.Start()

	// Start worker pool
	if err := workerPool.Start(); err != nil {
		log.Fatal("Failed to start worker pool", logger.NewField("error", err.Error()))
	}

	log.Info("Job Worker Service started successfully",
		logger.NewField("pool_size", cfg.Worker.PoolSize),
		logger.NewField("max_retries", cfg.Worker.MaxRetries),
		logger.NewField("job_timeout", cfg.Worker.JobTimeout.String()),
	)

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down Job Worker Service...")

	// Create a deadline for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Worker.GracePeriod)
	defer cancel()

	// Stop health monitoring
	healthMonitor.Stop()

	// Stop worker pool gracefully
	if err := workerPool.Stop(ctx); err != nil {
		log.Error("Error during worker pool shutdown", logger.NewField("error", err.Error()))
	}

	log.Info("Job Worker Service stopped")
}
