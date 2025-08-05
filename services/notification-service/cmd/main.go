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
	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/notification-service/internal/config"
	"github.com/sol-jobqueue/notification-service/internal/handlers"
	"github.com/sol-jobqueue/notification-service/internal/services"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Setup logging
	logger := setupLogger(cfg)

	logger.Info("Starting Sol JobQueue Notification Service...")

	// Create notification manager
	notificationManager := services.NewNotificationManager(cfg, logger)

	// Start notification manager
	if err := notificationManager.Start(); err != nil {
		logger.WithError(err).Fatal("Failed to start notification manager")
	}

	// Create HTTP server
	server := createServer(cfg, logger, notificationManager)

	// Start server in a goroutine
	go func() {
		logger.WithField("port", cfg.Server.Port).Info("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down notification service...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop HTTP server
	if err := server.Shutdown(ctx); err != nil {
		logger.WithError(err).Error("Failed to shutdown HTTP server gracefully")
	}

	// Stop notification manager
	if err := notificationManager.Stop(); err != nil {
		logger.WithError(err).Error("Failed to stop notification manager gracefully")
	}

	logger.Info("Notification service stopped")
}

// setupLogger configures the logger
func setupLogger(cfg *config.Config) *logrus.Logger {
	logger := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(cfg.Logging.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Set log format
	if cfg.Logging.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	return logger
}

// createServer creates and configures the HTTP server
func createServer(cfg *config.Config, logger *logrus.Logger, notificationManager *services.NotificationManager) *http.Server {
	// Set Gin mode
	if cfg.Logging.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Create health handler
	healthHandler := handlers.NewHealthHandler(notificationManager, logger)

	// Setup routes
	setupRoutes(router, healthHandler, notificationManager, logger)

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return server
}

// setupRoutes configures the HTTP routes
func setupRoutes(router *gin.Engine, healthHandler *handlers.HealthHandler, notificationManager *services.NotificationManager, logger *logrus.Logger) {
	// Health check routes
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/ready", healthHandler.ReadinessCheck)
	router.GET("/live", healthHandler.LivenessCheck)
	router.GET("/metrics", healthHandler.Metrics)

	// API routes
	api := router.Group("/api/v1")
	{
		// Notification routes
		notifications := api.Group("/notifications")
		{
			notifications.POST("/send", func(c *gin.Context) {
				// TODO: Implement send notification endpoint
				c.JSON(http.StatusOK, gin.H{"message": "Notification sent"})
			})

			notifications.POST("/test/email", func(c *gin.Context) {
				// TODO: Implement test email endpoint
				c.JSON(http.StatusOK, gin.H{"message": "Test email sent"})
			})

			notifications.POST("/test/webhook", func(c *gin.Context) {
				// TODO: Implement test webhook endpoint
				c.JSON(http.StatusOK, gin.H{"message": "Test webhook sent"})
			})
		}

		// Service info
		api.GET("/info", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"service":   "notification-service",
				"version":   "1.0.0",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			})
		})
	}

	// Root route
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service":   "Sol JobQueue Notification Service",
			"version":   "1.0.0",
			"status":    "running",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
