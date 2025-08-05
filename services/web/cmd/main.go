package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	// Setup logging
	logger := setupLogger()

	logger.Info("Starting Sol JobQueue Web Dashboard...")

	// Create HTTP server
	server := createServer(logger)

	// Start server in a goroutine
	go func() {
		logger.WithField("port", 8080).Info("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down web dashboard...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop HTTP server
	if err := server.Shutdown(ctx); err != nil {
		logger.WithError(err).Error("Failed to shutdown HTTP server gracefully")
	}

	logger.Info("Web dashboard stopped")
}

// setupLogger configures the logger
func setupLogger() *logrus.Logger {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	return logger
}

// createServer creates and configures the HTTP server
func createServer(logger *logrus.Logger) *http.Server {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create router
	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())

	// Setup routes
	setupRoutes(router, logger)

	// Create server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server
}

// setupRoutes configures the HTTP routes
func setupRoutes(router *gin.Engine, logger *logrus.Logger) {
	// Health check routes
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "web-dashboard",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	// Web routes
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "dashboard.html", gin.H{
			"Title": "Dashboard",
		})
	})

	router.GET("/jobs", func(c *gin.Context) {
		c.HTML(http.StatusOK, "jobs.html", gin.H{
			"Title": "Jobs",
		})
	})

	router.GET("/workers", func(c *gin.Context) {
		c.HTML(http.StatusOK, "workers.html", gin.H{
			"Title": "Workers",
		})
	})

	router.GET("/scheduler", func(c *gin.Context) {
		c.HTML(http.StatusOK, "scheduler.html", gin.H{
			"Title": "Scheduler",
		})
	})

	router.GET("/notifications", func(c *gin.Context) {
		c.HTML(http.StatusOK, "notifications.html", gin.H{
			"Title": "Notifications",
		})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Dashboard API
		api.GET("/dashboard/stats", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"total_jobs":     100,
				"running_jobs":   5,
				"completed_jobs": 85,
				"failed_jobs":    5,
				"pending_jobs":   5,
				"active_workers": 3,
				"total_workers":  5,
				"queue_size":     10,
				"last_updated":   time.Now().UTC().Format(time.RFC3339),
			})
		})

		// Jobs API
		api.POST("/jobs", func(c *gin.Context) {
			c.JSON(http.StatusCreated, gin.H{
				"id":     "job-123",
				"status": "pending",
			})
		})

		api.POST("/jobs/:id/cancel", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Job cancelled successfully",
			})
		})

		api.POST("/jobs/:id/retry", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"id":     c.Param("id"),
				"status": "pending",
			})
		})
	}

	// Service info
	router.GET("/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service":   "web-dashboard",
			"version":   "1.0.0",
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
