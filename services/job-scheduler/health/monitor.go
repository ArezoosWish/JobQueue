package health

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"go.uber.org/zap"

	"smart-job-queue/pkg/database/connections"
	"smart-job-queue/pkg/messaging/nats"
	"smart-job-queue/services/job-scheduler/scheduler"
)

// HealthMonitor monitors the health of the scheduler service
type HealthMonitor struct {
	scheduler *scheduler.JobScheduler
	dbConn    *connections.PostgresConnection
	natsConn  *nats.Connection
	logger    *zap.Logger
	ctx       context.Context
	cancel    context.CancelFunc
	ticker    *time.Ticker
	isRunning bool
	mu        sync.RWMutex
}

// NewHealthMonitor creates a new health monitor
func NewHealthMonitor(scheduler *scheduler.JobScheduler, dbConn *connections.PostgresConnection, natsConn *nats.Connection, logger *zap.Logger) *HealthMonitor {
	ctx, cancel := context.WithCancel(context.Background())

	return &HealthMonitor{
		scheduler: scheduler,
		dbConn:    dbConn,
		natsConn:  natsConn,
		logger:    logger,
		ctx:       ctx,
		cancel:    cancel,
		ticker:    time.NewTicker(30 * time.Second), // Check health every 30 seconds
	}
}

// Start starts the health monitor
func (hm *HealthMonitor) Start() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	if hm.isRunning {
		return
	}

	hm.isRunning = true
	hm.logger.Info("Health monitor started")

	go hm.monitor()
}

// Stop stops the health monitor
func (hm *HealthMonitor) Stop() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	if !hm.isRunning {
		return
	}

	hm.cancel()
	hm.ticker.Stop()
	hm.isRunning = false
	hm.logger.Info("Health monitor stopped")
}

// monitor is the main monitoring loop
func (hm *HealthMonitor) monitor() {
	for {
		select {
		case <-hm.ctx.Done():
			return
		case <-hm.ticker.C:
			hm.checkHealth()
		}
	}
}

// checkHealth performs health checks and publishes health events
func (hm *HealthMonitor) checkHealth() {
	health := hm.performHealthChecks()

	// Publish health event
	hm.publishHealthEvent(health)

	// Log health status
	if health.Status == "healthy" {
		hm.logger.Debug("Health check passed", zap.String("status", health.Status))
	} else {
		hm.logger.Warn("Health check failed",
			zap.String("status", health.Status),
			zap.String("error", health.Error),
		)
	}
}

// HealthStatus represents the health status of the scheduler service
type HealthStatus struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Error     string                 `json:"error,omitempty"`
	Details   map[string]interface{} `json:"details"`
}

// performHealthChecks performs all health checks
func (hm *HealthMonitor) performHealthChecks() *HealthStatus {
	health := &HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Details:   make(map[string]interface{}),
	}

	// Check database connectivity
	if err := hm.dbConn.HealthCheck(hm.ctx); err != nil {
		health.Status = "unhealthy"
		health.Error = "database connection failed"
		health.Details["database"] = map[string]interface{}{
			"status": "failed",
			"error":  err.Error(),
		}
	} else {
		health.Details["database"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	// Check NATS connectivity
	if err := hm.natsConn.HealthCheck(hm.ctx); err != nil {
		health.Status = "unhealthy"
		if health.Error == "" {
			health.Error = "NATS connection failed"
		} else {
			health.Error += "; NATS connection failed"
		}
		health.Details["nats"] = map[string]interface{}{
			"status": "failed",
			"error":  err.Error(),
		}
	} else {
		health.Details["nats"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	// Check scheduler health
	schedulerStats := hm.scheduler.GetStats()
	isRunning := schedulerStats["is_running"].(bool)
	totalJobs := schedulerStats["total_jobs"].(int)
	activeJobs := schedulerStats["active_jobs"].(int)

	if !isRunning {
		health.Status = "unhealthy"
		if health.Error == "" {
			health.Error = "scheduler not running"
		} else {
			health.Error += "; scheduler not running"
		}
	}

	if totalJobs == 0 {
		health.Status = "degraded"
		if health.Error == "" {
			health.Error = "no scheduled jobs"
		} else {
			health.Error += "; no scheduled jobs"
		}
	}

	health.Details["scheduler"] = map[string]interface{}{
		"status":      health.Status,
		"is_running":  isRunning,
		"total_jobs":  totalJobs,
		"active_jobs": activeJobs,
		"next_run":    schedulerStats["next_run"],
		"last_run":    schedulerStats["last_run"],
	}

	return health
}

// publishHealthEvent publishes a health event to NATS
func (hm *HealthMonitor) publishHealthEvent(health *HealthStatus) {
	event := map[string]interface{}{
		"service":   "job-scheduler",
		"status":    health.Status,
		"timestamp": health.Timestamp,
		"details":   health.Details,
	}

	if health.Error != "" {
		event["error"] = health.Error
	}

	eventData, err := json.Marshal(event)
	if err != nil {
		hm.logger.Error("Failed to marshal health event", zap.Error(err))
		return
	}

	if err := hm.natsConn.Publish("scheduler.health", eventData); err != nil {
		hm.logger.Error("Failed to publish health event", zap.Error(err))
	}
}

// GetHealth returns the current health status
func (hm *HealthMonitor) GetHealth() *HealthStatus {
	return hm.performHealthChecks()
}

// IsHealthy returns true if the service is healthy
func (hm *HealthMonitor) IsHealthy() bool {
	health := hm.performHealthChecks()
	return health.Status == "healthy"
}
