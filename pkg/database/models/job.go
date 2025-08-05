package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// JobPriority represents the priority of a job
type JobPriority string

const (
	JobPriorityLow      JobPriority = "low"
	JobPriorityNormal   JobPriority = "normal"
	JobPriorityHigh     JobPriority = "high"
	JobPriorityCritical JobPriority = "critical"
)

// JobType represents the type of job
type JobType string

const (
	JobTypeImageResize JobType = "image_resize"
	JobTypeEmailBatch  JobType = "email_batch"
	JobTypeDataExport  JobType = "data_export"
	JobTypeMLInference JobType = "ml_inference"
	JobTypeWebhookCall JobType = "webhook_call"
	JobTypeFileCleanup JobType = "file_cleanup"
	JobTypeCustom      JobType = "custom"
)

// Job represents a job in the system
type Job struct {
	ID                    uuid.UUID      `json:"id" db:"id"`
	JobID                 string         `json:"job_id" db:"job_id"`
	Type                  JobType        `json:"type" db:"type"`
	Priority              JobPriority    `json:"priority" db:"priority"`
	Status                JobStatus      `json:"status" db:"status"`
	Payload               JSONB          `json:"payload" db:"payload"`
	Metadata              JSONB          `json:"metadata" db:"metadata"`
	Config                JSONB          `json:"config" db:"config"`
	ScheduledAt           *time.Time     `json:"scheduled_at" db:"scheduled_at"`
	StartedAt             *time.Time     `json:"started_at" db:"started_at"`
	CompletedAt           *time.Time     `json:"completed_at" db:"completed_at"`
	Timeout               *time.Duration `json:"timeout" db:"timeout"`
	RetryCount            int            `json:"retry_count" db:"retry_count"`
	MaxRetries            int            `json:"max_retries" db:"max_retries"`
	RetryDelay            *time.Duration `json:"retry_delay" db:"retry_delay"`
	RetryBackoff          *time.Duration `json:"retry_backoff" db:"retry_backoff"`
	Dependencies          StringArray    `json:"dependencies" db:"dependencies"`
	DependenciesCompleted bool           `json:"dependencies_completed" db:"dependencies_completed"`
	WorkerID              *uuid.UUID     `json:"worker_id" db:"worker_id"`
	WorkerName            *string        `json:"worker_name" db:"worker_name"`
	Result                JSONB          `json:"result" db:"result"`
	Error                 *string        `json:"error" db:"error"`
	Progress              *float64       `json:"progress" db:"progress"`
	ProgressMessage       *string        `json:"progress_message" db:"progress_message"`
	Tags                  StringArray    `json:"tags" db:"tags"`
	CreatedAt             time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at" db:"updated_at"`
}

// JobCreate represents the data needed to create a new job
type JobCreate struct {
	JobID        string         `json:"job_id" validate:"required"`
	Type         JobType        `json:"type" validate:"required"`
	Priority     JobPriority    `json:"priority"`
	Payload      JSONB          `json:"payload"`
	Metadata     JSONB          `json:"metadata"`
	Config       JSONB          `json:"config"`
	ScheduledAt  *time.Time     `json:"scheduled_at"`
	Timeout      *time.Duration `json:"timeout"`
	MaxRetries   int            `json:"max_retries"`
	RetryDelay   *time.Duration `json:"retry_delay"`
	RetryBackoff *time.Duration `json:"retry_backoff"`
	Dependencies StringArray    `json:"dependencies"`
	Tags         StringArray    `json:"tags"`
}

// JobUpdate represents the data that can be updated for a job
type JobUpdate struct {
	Status                *JobStatus     `json:"status"`
	Payload               *JSONB         `json:"payload"`
	Metadata              *JSONB         `json:"metadata"`
	Config                *JSONB         `json:"config"`
	ScheduledAt           *time.Time     `json:"scheduled_at"`
	StartedAt             *time.Time     `json:"started_at"`
	CompletedAt           *time.Time     `json:"completed_at"`
	Timeout               *time.Duration `json:"timeout"`
	RetryCount            *int           `json:"retry_count"`
	MaxRetries            *int           `json:"max_retries"`
	RetryDelay            *time.Duration `json:"retry_delay"`
	RetryBackoff          *time.Duration `json:"retry_backoff"`
	Dependencies          *StringArray   `json:"dependencies"`
	DependenciesCompleted *bool          `json:"dependencies_completed"`
	WorkerID              *uuid.UUID     `json:"worker_id"`
	WorkerName            *string        `json:"worker_name"`
	Result                *JSONB         `json:"result"`
	Error                 *string        `json:"error"`
	Progress              *float64       `json:"progress"`
	ProgressMessage       *string        `json:"progress_message"`
	Tags                  *StringArray   `json:"tags"`
}

// JobFilter represents filters for querying jobs
type JobFilter struct {
	Status                *JobStatus   `json:"status"`
	Type                  *JobType     `json:"type"`
	Priority              *JobPriority `json:"priority"`
	WorkerID              *uuid.UUID   `json:"worker_id"`
	Tags                  StringArray  `json:"tags"`
	DependenciesCompleted *bool        `json:"dependencies_completed"`
	CreatedAfter          *time.Time   `json:"created_after"`
	CreatedBefore         *time.Time   `json:"created_before"`
	Limit                 *int         `json:"limit"`
	Offset                *int         `json:"offset"`
}

// JobStats represents job statistics
type JobStats struct {
	TotalJobs            int64                 `json:"total_jobs"`
	PendingJobs          int64                 `json:"pending_jobs"`
	RunningJobs          int64                 `json:"running_jobs"`
	CompletedJobs        int64                 `json:"completed_jobs"`
	FailedJobs           int64                 `json:"failed_jobs"`
	CancelledJobs        int64                 `json:"cancelled_jobs"`
	AverageExecutionTime *time.Duration        `json:"average_execution_time"`
	SuccessRate          float64               `json:"success_rate"`
	JobsByType           map[JobType]int64     `json:"jobs_by_type"`
	JobsByPriority       map[JobPriority]int64 `json:"jobs_by_priority"`
}

// JSONB represents a JSONB field in PostgreSQL
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into JSONB", value)
	}

	return json.Unmarshal(bytes, j)
}

// StringArray represents a string array field in PostgreSQL
type StringArray []string

// Value implements the driver.Valuer interface
func (s StringArray) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return s, nil
}

// Scan implements the sql.Scanner interface
func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}

	switch v := value.(type) {
	case []string:
		*s = v
	case []interface{}:
		result := make([]string, len(v))
		for i, item := range v {
			if str, ok := item.(string); ok {
				result[i] = str
			} else {
				return fmt.Errorf("cannot scan %T into StringArray", value)
			}
		}
		*s = result
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}

	return nil
}

// IsValidStatus checks if a job status is valid
func (s JobStatus) IsValid() bool {
	switch s {
	case JobStatusPending, JobStatusRunning, JobStatusCompleted, JobStatusFailed, JobStatusCancelled:
		return true
	default:
		return false
	}
}

// IsValidPriority checks if a job priority is valid
func (p JobPriority) IsValid() bool {
	switch p {
	case JobPriorityLow, JobPriorityNormal, JobPriorityHigh, JobPriorityCritical:
		return true
	default:
		return false
	}
}

// IsValidType checks if a job type is valid
func (t JobType) IsValid() bool {
	switch t {
	case JobTypeImageResize, JobTypeEmailBatch, JobTypeDataExport, JobTypeMLInference, JobTypeWebhookCall, JobTypeFileCleanup, JobTypeCustom:
		return true
	default:
		return false
	}
}

// CanTransitionTo checks if a job can transition to the given status
func (s JobStatus) CanTransitionTo(target JobStatus) bool {
	switch s {
	case JobStatusPending:
		return target == JobStatusRunning || target == JobStatusCancelled
	case JobStatusRunning:
		return target == JobStatusCompleted || target == JobStatusFailed || target == JobStatusCancelled
	case JobStatusCompleted, JobStatusFailed, JobStatusCancelled:
		return false // Terminal states
	default:
		return false
	}
}

// IsTerminal checks if a job status is a terminal state
func (s JobStatus) IsTerminal() bool {
	return s == JobStatusCompleted || s == JobStatusFailed || s == JobStatusCancelled
}

// IsActive checks if a job status is active (not terminal)
func (s JobStatus) IsActive() bool {
	return !s.IsTerminal()
}
