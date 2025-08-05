package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"smart-job-queue/pkg/database/models"
	"smart-job-queue/pkg/database/repositories"
	"smart-job-queue/pkg/messaging/nats"
)

// JobHandler handles job-related HTTP requests
type JobHandler struct {
	jobRepo  *repositories.JobRepository
	natsConn *nats.Connection
	logger   *zap.Logger
}

// NewJobHandler creates a new job handler
func NewJobHandler(jobRepo *repositories.JobRepository, natsConn *nats.Connection, logger *zap.Logger) *JobHandler {
	return &JobHandler{
		jobRepo:  jobRepo,
		natsConn: natsConn,
		logger:   logger,
	}
}

// CreateJobRequest represents a job creation request
type CreateJobRequest struct {
	Type     string                 `json:"type" binding:"required"`
	Priority string                 `json:"priority" binding:"required"`
	Payload  map[string]interface{} `json:"payload" binding:"required"`
	Schedule *time.Time             `json:"schedule,omitempty"`
	Timeout  *time.Duration         `json:"timeout,omitempty"`
	Tags     []string               `json:"tags,omitempty"`
}

// CreateJob handles job creation requests
func (h *JobHandler) CreateJob(c *gin.Context) {
	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// Validate job type
	jobType := models.JobType(req.Type)
	if !jobType.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid job type",
			"message": "Supported types: image_resize, email_batch, data_export, ml_inference, webhook_call, file_cleanup, custom",
		})
		return
	}

	// Validate priority
	priority := models.JobPriority(req.Priority)
	if !priority.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid priority",
			"message": "Supported priorities: critical, high, medium, low",
		})
		return
	}

	// Create job
	jobCreate := &models.JobCreate{
		Type:        jobType,
		Priority:    priority,
		Payload:     models.JSONB(req.Payload),
		ScheduledAt: req.Schedule,
		Timeout:     req.Timeout,
		Tags:        models.StringArray(req.Tags),
	}

	job, err := h.jobRepo.Create(c.Request.Context(), jobCreate)
	if err != nil {
		h.logger.Error("Failed to create job", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create job",
			"message": "Internal server error",
		})
		return
	}

	// Publish job created event
	event := map[string]interface{}{
		"job_id":    job.JobID,
		"type":      job.Type,
		"priority":  job.Priority,
		"status":    job.Status,
		"timestamp": time.Now(),
	}

	eventData, _ := json.Marshal(event)
	if err := h.natsConn.Publish("job.created", eventData); err != nil {
		h.logger.Error("Failed to publish job created event", zap.Error(err))
		// Don't fail the request, just log the error
	}

	h.logger.Info("Job created successfully", zap.String("job_id", job.JobID))

	c.JSON(http.StatusCreated, gin.H{
		"job": job,
	})
}

// GetJob handles job retrieval requests
func (h *JobHandler) GetJob(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Job ID required",
			"message": "Please provide a valid job ID",
		})
		return
	}

	job, err := h.jobRepo.GetByID(c.Request.Context(), jobID)
	if err != nil {
		h.logger.Error("Failed to get job", zap.String("job_id", jobID), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Job not found",
			"message": "The specified job was not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"job": job,
	})
}

// ListJobs handles job listing requests
func (h *JobHandler) ListJobs(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	status := c.Query("status")
	jobType := c.Query("type")
	priority := c.Query("priority")

	// Create filter
	statusFilter := models.JobStatus(status)
	typeFilter := models.JobType(jobType)
	priorityFilter := models.JobPriority(priority)

	filter := &models.JobFilter{
		Limit:    &limit,
		Status:   &statusFilter,
		Type:     &typeFilter,
		Priority: &priorityFilter,
	}

	jobs, err := h.jobRepo.List(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("Failed to list jobs", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list jobs",
			"message": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobs":  jobs,
		"page":  page,
		"limit": limit,
	})
}

// CancelJob handles job cancellation requests
func (h *JobHandler) CancelJob(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Job ID required",
			"message": "Please provide a valid job ID",
		})
		return
	}

	// Get current job status
	job, err := h.jobRepo.GetByID(c.Request.Context(), jobID)
	if err != nil {
		h.logger.Error("Failed to get job for cancellation", zap.String("job_id", jobID), zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Job not found",
			"message": "The specified job was not found",
		})
		return
	}

	// Check if job can be cancelled
	if job.Status.IsTerminal() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Job cannot be cancelled",
			"message": "Job is already in a terminal state",
		})
		return
	}

	// Update job status to cancelled
	status := models.JobStatusCancelled
	now := time.Now()
	update := &models.JobUpdate{
		Status:      &status,
		CompletedAt: &now,
	}

	updatedJob, err := h.jobRepo.Update(c.Request.Context(), jobID, update)
	if err != nil {
		h.logger.Error("Failed to cancel job", zap.String("job_id", jobID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to cancel job",
			"message": "Internal server error",
		})
		return
	}

	// Publish job cancelled event
	event := map[string]interface{}{
		"job_id":    job.JobID,
		"status":    "cancelled",
		"timestamp": time.Now(),
	}

	eventData, _ := json.Marshal(event)
	if err := h.natsConn.Publish("job.cancelled", eventData); err != nil {
		h.logger.Error("Failed to publish job cancelled event", zap.Error(err))
	}

	h.logger.Info("Job cancelled successfully", zap.String("job_id", jobID))

	c.JSON(http.StatusOK, gin.H{
		"job": updatedJob,
	})
}

// UpdateJob handles job update requests
func (h *JobHandler) UpdateJob(c *gin.Context) {
	jobID := c.Param("id")
	if jobID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Job ID required",
			"message": "Please provide a valid job ID",
		})
		return
	}

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// Create update object
	update := &models.JobUpdate{}

	// Update fields based on request
	// Note: Priority cannot be updated after job creation

	if payload, ok := req["payload"].(map[string]interface{}); ok {
		jsonPayload := models.JSONB(payload)
		update.Payload = &jsonPayload
	}

	if tags, ok := req["tags"].([]interface{}); ok {
		var stringTags []string
		for _, tag := range tags {
			if str, ok := tag.(string); ok {
				stringTags = append(stringTags, str)
			}
		}
		tagArray := models.StringArray(stringTags)
		update.Tags = &tagArray
	}

	// Update job
	updatedJob, err := h.jobRepo.Update(c.Request.Context(), jobID, update)
	if err != nil {
		h.logger.Error("Failed to update job", zap.String("job_id", jobID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update job",
			"message": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"job": updatedJob,
	})
}

// GetStats handles job statistics requests
func (h *JobHandler) GetStats(c *gin.Context) {
	stats, err := h.jobRepo.GetStats(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get job stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get statistics",
			"message": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}

// GetMetrics handles metrics requests
func (h *JobHandler) GetMetrics(c *gin.Context) {
	// Get NATS connection stats
	natsStats := h.natsConn.GetStats()

	metrics := gin.H{
		"nats": gin.H{
			"in_msgs":    natsStats.InMsgs,
			"out_msgs":   natsStats.OutMsgs,
			"in_bytes":   natsStats.InBytes,
			"out_bytes":  natsStats.OutBytes,
			"reconnects": natsStats.Reconnects,
		},
		"timestamp": time.Now(),
	}

	c.JSON(http.StatusOK, metrics)
}
