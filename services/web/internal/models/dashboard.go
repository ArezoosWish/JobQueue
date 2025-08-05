package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DashboardStats represents overall system statistics
type DashboardStats struct {
	TotalJobs       int64     `json:"total_jobs"`
	RunningJobs     int64     `json:"running_jobs"`
	CompletedJobs   int64     `json:"completed_jobs"`
	FailedJobs      int64     `json:"failed_jobs"`
	PendingJobs     int64     `json:"pending_jobs"`
	ActiveWorkers   int64     `json:"active_workers"`
	TotalWorkers    int64     `json:"total_workers"`
	QueueSize       int64     `json:"queue_size"`
	LastUpdated     time.Time `json:"last_updated"`
	ServicesStatus  map[string]ServiceStatus `json:"services_status"`
}

// ServiceStatus represents the status of a service
type ServiceStatus struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"` // healthy, unhealthy, unknown
	URL       string    `json:"url"`
	LastCheck time.Time `json:"last_check"`
	Error     string    `json:"error,omitempty"`
}

// Job represents a job in the system
type Job struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Priority    string                 `json:"priority"`
	Status      string                 `json:"status"`
	Data        map[string]interface{} `json:"data"`
	CreatedAt   time.Time              `json:"created_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    *time.Duration         `json:"duration,omitempty"`
	Result      interface{}            `json:"result,omitempty"`
	Error       string                 `json:"error,omitempty"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetries  int                    `json:"max_retries"`
	WorkerID    string                 `json:"worker_id,omitempty"`
}

// Worker represents a worker in the system
type Worker struct {
	ID           string    `json:"id"`
	Status       string    `json:"status"` // idle, busy, offline
	CurrentJob   *string   `json:"current_job,omitempty"`
	JobsProcessed int64    `json:"jobs_processed"`
	LastSeen     time.Time `json:"last_seen"`
	Capabilities []string  `json:"capabilities"`
}

// JobSubmission represents a job submission request
type JobSubmission struct {
	Type       string                 `json:"type"`
	Priority   string                 `json:"priority"`
	Data       map[string]interface{} `json:"data"`
	ScheduledAt *time.Time            `json:"scheduled_at,omitempty"`
	Timeout    *time.Duration         `json:"timeout,omitempty"`
	MaxRetries int                    `json:"max_retries"`
}

// JobFilter represents job filtering criteria
type JobFilter struct {
	Status    []string `json:"status,omitempty"`
	Type      []string `json:"type,omitempty"`
	Priority  []string `json:"priority,omitempty"`
	WorkerID  string   `json:"worker_id,omitempty"`
	Limit     int      `json:"limit"`
	Offset    int      `json:"offset"`
	SortBy    string   `json:"sort_by"`
	SortOrder string   `json:"sort_order"` // asc, desc
}

// JobList represents a paginated list of jobs
type JobList struct {
	Jobs       []Job `json:"jobs"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}

// SystemEvent represents a system event
type SystemEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	Severity  string                 `json:"severity"` // info, warning, error
}

// ChartData represents data for charts
type ChartData struct {
	Labels   []string    `json:"labels"`
	Datasets []Dataset   `json:"datasets"`
}

// Dataset represents a dataset for charts
type Dataset struct {
	Label string        `json:"label"`
	Data  []interface{} `json:"data"`
	Color string        `json:"color,omitempty"`
}

// NewJobSubmission creates a new job submission
func NewJobSubmission(jobType, priority string, data map[string]interface{}) *JobSubmission {
	return &JobSubmission{
		Type:       jobType,
		Priority:   priority,
		Data:       data,
		MaxRetries: 3,
	}
}

// NewJobFilter creates a new job filter
func NewJobFilter() *JobFilter {
	return &JobFilter{
		Limit:     50,
		Offset:    0,
		SortBy:    "created_at",
		SortOrder: "desc",
	}
}

// ToJSON converts the job submission to JSON
func (js *JobSubmission) ToJSON() ([]byte, error) {
	return json.Marshal(js)
}

// FromJSON creates a job submission from JSON
func JobSubmissionFromJSON(data []byte) (*JobSubmission, error) {
	var submission JobSubmission
	err := json.Unmarshal(data, &submission)
	if err != nil {
		return nil, err
	}
	return &submission, nil
}

// GetPriorityColor returns the color for a priority
func GetPriorityColor(priority string) string {
	switch priority {
	case "high":
		return "red"
	case "medium":
		return "yellow"
	case "low":
		return "green"
	default:
		return "gray"
	}
}

// GetStatusColor returns the color for a status
func GetStatusColor(status string) string {
	switch status {
	case "completed":
		return "green"
	case "failed":
		return "red"
	case "running":
		return "blue"
	case "pending":
		return "yellow"
	case "cancelled":
		return "gray"
	default:
		return "gray"
	}
}

// GetStatusIcon returns the icon for a status
func GetStatusIcon(status string) string {
	switch status {
	case "completed":
		return "✓"
	case "failed":
		return "✗"
	case "running":
		return "▶"
	case "pending":
		return "⏳"
	case "cancelled":
		return "⊘"
	default:
		return "?"
	}
}

// FormatDuration formats a duration for display
func FormatDuration(d time.Duration) string {
	if d < time.Second {
		return d.String()
	}
	if d < time.Minute {
		return d.Round(time.Second).String()
	}
	if d < time.Hour {
		return d.Round(time.Minute).String()
	}
	return d.Round(time.Hour).String()
}

// GenerateJobID generates a new job ID
func GenerateJobID() string {
	return uuid.New().String()
} 