package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"smart-job-queue/config"
	"smart-job-queue/pkg/database/connections"
	"smart-job-queue/pkg/database/repositories"
	"smart-job-queue/pkg/logger"
	"smart-job-queue/pkg/messaging/nats"
	"smart-job-queue/services/job-scheduler/health"
	"smart-job-queue/services/job-scheduler/scheduler"
)

func main() {
	// Load configuration first
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	// Initialize logger
	log, err := logger.NewProductionLogger("job-scheduler", "1.0.0", cfg.Environment)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer log.Sync()

	log.Info("Starting Job Scheduler Service...")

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

	// Initialize job scheduler
	jobScheduler := scheduler.NewJobScheduler(jobRepo, natsConn, zapLogger)

	// Initialize health monitor
	healthMonitor := health.NewHealthMonitor(jobScheduler, dbConn, natsConn, zapLogger)

	// Start health monitoring
	go healthMonitor.Start()

	// Start job scheduler
	if err := jobScheduler.Start(); err != nil {
		log.Fatal("Failed to start job scheduler", logger.NewField("error", err.Error()))
	}

	log.Info("Job Scheduler Service started successfully")

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down Job Scheduler Service...")

	// Create a deadline for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop health monitoring
	healthMonitor.Stop()

	// Stop job scheduler gracefully
	if err := jobScheduler.Stop(ctx); err != nil {
		log.Error("Error during job scheduler shutdown", logger.NewField("error", err.Error()))
	}

	log.Info("Job Scheduler Service stopped")
}
