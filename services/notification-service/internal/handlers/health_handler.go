package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/notification-service/internal/services"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	notificationManager *services.NotificationManager
	logger              *logrus.Logger
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(notificationManager *services.NotificationManager, logger *logrus.Logger) *HealthHandler {
	return &HealthHandler{
		notificationManager: notificationManager,
		logger:              logger,
	}
}

// HealthCheck handles health check requests
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	start := time.Now()

	// Get service stats
	stats := h.notificationManager.GetStats()

	// Check if services are healthy
	healthy := true
	status := "healthy"

	// Check NATS connection
	if !stats["nats_connected"].(bool) {
		healthy = false
		status = "unhealthy"
	}

	// Prepare response
	response := gin.H{
		"status":    status,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "notification-service",
		"version":   "1.0.0",
		"uptime":    time.Since(start).String(),
		"stats":     stats,
	}

	// Set response status
	if healthy {
		c.JSON(http.StatusOK, response)
	} else {
		c.JSON(http.StatusServiceUnavailable, response)
	}
}

// ReadinessCheck handles readiness check requests
func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	// Check if the service is ready to handle requests
	ready := true
	status := "ready"

	// Get service stats
	stats := h.notificationManager.GetStats()

	// Check if NATS is connected
	if !stats["nats_connected"].(bool) {
		ready = false
		status = "not_ready"
	}

	response := gin.H{
		"status":    status,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "notification-service",
		"ready":     ready,
	}

	if ready {
		c.JSON(http.StatusOK, response)
	} else {
		c.JSON(http.StatusServiceUnavailable, response)
	}
}

// LivenessCheck handles liveness check requests
func (h *HealthHandler) LivenessCheck(c *gin.Context) {
	response := gin.H{
		"status":    "alive",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "notification-service",
	}

	c.JSON(http.StatusOK, response)
}

// Metrics returns service metrics
func (h *HealthHandler) Metrics(c *gin.Context) {
	stats := h.notificationManager.GetStats()

	response := gin.H{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "notification-service",
		"metrics":   stats,
	}

	c.JSON(http.StatusOK, response)
}
