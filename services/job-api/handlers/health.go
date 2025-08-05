package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"smart-job-queue/pkg/database/connections"
	"smart-job-queue/pkg/messaging/nats"
)

// HealthCheck handles basic health check requests
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "job-api",
	})
}

// ReadyCheck handles readiness check requests
func ReadyCheck(dbConn *connections.PostgresConnection, natsConn *nats.Connection) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check database connectivity
		if err := dbConn.HealthCheck(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":  "not ready",
				"service": "job-api",
				"error":   "database connection failed",
			})
			return
		}

		// Check NATS connectivity
		if err := natsConn.HealthCheck(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":  "not ready",
				"service": "job-api",
				"error":   "NATS connection failed",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "ready",
			"service": "job-api",
		})
	}
}
