package models

import (
	"time"

	"github.com/google/uuid"
)

// WorkerStatus represents the status of a worker
type WorkerStatus string

const (
	WorkerStatusActive   WorkerStatus = "active"
	WorkerStatusInactive WorkerStatus = "inactive"
	WorkerStatusBusy     WorkerStatus = "busy"
	WorkerStatusError    WorkerStatus = "error"
)

// Worker represents a worker instance in the system
type Worker struct {
	ID                    uuid.UUID      `json:"id" db:"id"`
	WorkerID              string         `json:"worker_id" db:"worker_id"`
	Name                  string         `json:"name" db:"name"`
	Hostname              string         `json:"hostname" db:"hostname"`
	Status                WorkerStatus   `json:"status" db:"status"`
	LastHeartbeat         *time.Time     `json:"last_heartbeat" db:"last_heartbeat"`
	SupportedJobTypes     StringArray    `json:"supported_job_types" db:"supported_job_types"`
	MaxConcurrentJobs     int            `json:"max_concurrent_jobs" db:"max_concurrent_jobs"`
	CurrentJobs           int            `json:"current_jobs" db:"current_jobs"`
	TotalJobsProcessed    int64          `json:"total_jobs_processed" db:"total_jobs_processed"`
	SuccessfulJobs        int64          `json:"successful_jobs" db:"successful_jobs"`
	FailedJobs            int64          `json:"failed_jobs" db:"failed_jobs"`
	AverageProcessingTime *time.Duration `json:"average_processing_time" db:"average_processing_time"`
	CPUUsage              *float64       `json:"cpu_usage" db:"cpu_usage"`
	MemoryUsage           *float64       `json:"memory_usage" db:"memory_usage"`
	DiskUsage             *float64       `json:"disk_usage" db:"disk_usage"`
	Version               string         `json:"version" db:"version"`
	Metadata              JSONB          `json:"metadata" db:"metadata"`
	CreatedAt             time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at" db:"updated_at"`
}

// WorkerCreate represents the data needed to create a new worker
type WorkerCreate struct {
	WorkerID          string      `json:"worker_id" validate:"required"`
	Name              string      `json:"name" validate:"required"`
	Hostname          string      `json:"hostname" validate:"required"`
	SupportedJobTypes StringArray `json:"supported_job_types"`
	MaxConcurrentJobs int         `json:"max_concurrent_jobs"`
	Version           string      `json:"version"`
	Metadata          JSONB       `json:"metadata"`
}

// WorkerUpdate represents the data that can be updated for a worker
type WorkerUpdate struct {
	Status                *WorkerStatus  `json:"status"`
	LastHeartbeat         *time.Time     `json:"last_heartbeat"`
	SupportedJobTypes     *StringArray   `json:"supported_job_types"`
	MaxConcurrentJobs     *int           `json:"max_concurrent_jobs"`
	CurrentJobs           *int           `json:"current_jobs"`
	TotalJobsProcessed    *int64         `json:"total_jobs_processed"`
	SuccessfulJobs        *int64         `json:"successful_jobs"`
	FailedJobs            *int64         `json:"failed_jobs"`
	AverageProcessingTime *time.Duration `json:"average_processing_time"`
	CPUUsage              *float64       `json:"cpu_usage"`
	MemoryUsage           *float64       `json:"memory_usage"`
	DiskUsage             *float64       `json:"disk_usage"`
	Version               *string        `json:"version"`
	Metadata              *JSONB         `json:"metadata"`
}

// WorkerFilter represents filters for querying workers
type WorkerFilter struct {
	Status              *WorkerStatus `json:"status"`
	SupportedJobTypes   StringArray   `json:"supported_job_types"`
	Hostname            *string       `json:"hostname"`
	LastHeartbeatAfter  *time.Time    `json:"last_heartbeat_after"`
	LastHeartbeatBefore *time.Time    `json:"last_heartbeat_before"`
	Limit               *int          `json:"limit"`
	Offset              *int          `json:"offset"`
}

// WorkerStats represents worker statistics
type WorkerStats struct {
	TotalWorkers          int64                  `json:"total_workers"`
	ActiveWorkers         int64                  `json:"active_workers"`
	InactiveWorkers       int64                  `json:"inactive_workers"`
	BusyWorkers           int64                  `json:"busy_workers"`
	ErrorWorkers          int64                  `json:"error_workers"`
	TotalJobsProcessed    int64                  `json:"total_jobs_processed"`
	AverageProcessingTime *time.Duration         `json:"average_processing_time"`
	SuccessRate           float64                `json:"success_rate"`
	WorkersByStatus       map[WorkerStatus]int64 `json:"workers_by_status"`
}

// IsValidStatus checks if a worker status is valid
func (s WorkerStatus) IsValid() bool {
	switch s {
	case WorkerStatusActive, WorkerStatusInactive, WorkerStatusBusy, WorkerStatusError:
		return true
	default:
		return false
	}
}

// IsHealthy checks if a worker is healthy based on its last heartbeat
func (w *Worker) IsHealthy(timeout time.Duration) bool {
	if w.LastHeartbeat == nil {
		return false
	}
	return time.Since(*w.LastHeartbeat) < timeout
}

// CanAcceptJob checks if a worker can accept a new job
func (w *Worker) CanAcceptJob() bool {
	return w.Status == WorkerStatusActive && w.CurrentJobs < w.MaxConcurrentJobs
}

// SupportsJobType checks if a worker supports a specific job type
func (w *Worker) SupportsJobType(jobType JobType) bool {
	for _, supportedType := range w.SupportedJobTypes {
		if supportedType == string(jobType) {
			return true
		}
	}
	return false
}
