package services

import (
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/web/internal/config"
	"github.com/sol-jobqueue/web/internal/models"
)

// DashboardService orchestrates data from all services
type DashboardService struct {
	config *config.Config
	logger *logrus.Logger
	client *http.Client
}

// NewDashboardService creates a new dashboard service
func NewDashboardService(cfg *config.Config, logger *logrus.Logger) *DashboardService {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	return &DashboardService{
		config: cfg,
		logger: logger,
		client: client,
	}
}

// GetDashboardStats returns overall system statistics
func (s *DashboardService) GetDashboardStats() (*models.DashboardStats, error) {
	stats := &models.DashboardStats{
		LastUpdated:    time.Now(),
		ServicesStatus: make(map[string]models.ServiceStatus),
	}

	// Mock data for now
	stats.TotalJobs = 100
	stats.RunningJobs = 5
	stats.CompletedJobs = 85
	stats.FailedJobs = 5
	stats.PendingJobs = 5
	stats.ActiveWorkers = 3
	stats.TotalWorkers = 5
	stats.QueueSize = 10

	// Mock service status
	stats.ServicesStatus["Job Service"] = models.ServiceStatus{
		Name:      "Job Service",
		Status:    "healthy",
		URL:       s.config.Services.JobService.URL,
		LastCheck: time.Now(),
	}
	stats.ServicesStatus["Worker Service"] = models.ServiceStatus{
		Name:      "Worker Service",
		Status:    "healthy",
		URL:       s.config.Services.WorkerService.URL,
		LastCheck: time.Now(),
	}
	stats.ServicesStatus["Scheduler Service"] = models.ServiceStatus{
		Name:      "Scheduler Service",
		Status:    "healthy",
		URL:       s.config.Services.SchedulerService.URL,
		LastCheck: time.Now(),
	}
	stats.ServicesStatus["Notification Service"] = models.ServiceStatus{
		Name:      "Notification Service",
		Status:    "healthy",
		URL:       s.config.Services.NotificationService.URL,
		LastCheck: time.Now(),
	}

	return stats, nil
}

// GetRecentJobs returns recent jobs
func (s *DashboardService) GetRecentJobs(limit int) ([]models.Job, error) {
	// Mock data for now
	jobs := []models.Job{
		{
			ID:        "job-1",
			Type:      "email",
			Priority:  "high",
			Status:    "completed",
			CreatedAt: time.Now().Add(-time.Hour),
		},
		{
			ID:        "job-2",
			Type:      "webhook",
			Priority:  "medium",
			Status:    "running",
			CreatedAt: time.Now().Add(-30 * time.Minute),
		},
		{
			ID:        "job-3",
			Type:      "file_cleanup",
			Priority:  "low",
			Status:    "pending",
			CreatedAt: time.Now().Add(-15 * time.Minute),
		},
	}

	return jobs, nil
}

// GetJobs returns jobs with filtering
func (s *DashboardService) GetJobs(filter *models.JobFilter) (*models.JobList, error) {
	jobs, err := s.GetRecentJobs(filter.Limit)
	if err != nil {
		return nil, err
	}

	return &models.JobList{
		Jobs:       jobs,
		Total:      int64(len(jobs)),
		Page:       1,
		PageSize:   filter.Limit,
		TotalPages: 1,
	}, nil
}

// GetJob returns a single job
func (s *DashboardService) GetJob(jobID string) (*models.Job, error) {
	// Mock data for now
	job := &models.Job{
		ID:          jobID,
		Type:        "email",
		Priority:    "high",
		Status:      "completed",
		CreatedAt:   time.Now().Add(-time.Hour),
		CompletedAt: func() *time.Time { t := time.Now(); return &t }(),
		Result:      "Email sent successfully",
	}

	return job, nil
}

// GetWorkers returns all workers
func (s *DashboardService) GetWorkers() ([]models.Worker, error) {
	// Mock data for now
	workers := []models.Worker{
		{
			ID:            "worker-1",
			Status:        "busy",
			JobsProcessed: 50,
			LastSeen:      time.Now(),
			Capabilities:  []string{"email", "webhook"},
		},
		{
			ID:            "worker-2",
			Status:        "idle",
			JobsProcessed: 30,
			LastSeen:      time.Now(),
			Capabilities:  []string{"file_cleanup"},
		},
	}

	return workers, nil
}

// GetSchedules returns all schedules
func (s *DashboardService) GetSchedules() ([]interface{}, error) {
	// Mock data for now
	return []interface{}{}, nil
}

// GetNotifications returns recent notifications
func (s *DashboardService) GetNotifications() ([]interface{}, error) {
	// Mock data for now
	return []interface{}{}, nil
}

// SubmitJob submits a new job
func (s *DashboardService) SubmitJob(submission *models.JobSubmission) (*models.Job, error) {
	// Mock job creation
	job := &models.Job{
		ID:         models.GenerateJobID(),
		Type:       submission.Type,
		Priority:   submission.Priority,
		Status:     "pending",
		Data:       submission.Data,
		CreatedAt:  time.Now(),
		MaxRetries: submission.MaxRetries,
	}

	return job, nil
}

// CancelJob cancels a job
func (s *DashboardService) CancelJob(jobID string) error {
	// Mock cancellation
	return nil
}

// RetryJob retries a failed job
func (s *DashboardService) RetryJob(jobID string) (*models.Job, error) {
	// Mock retry
	job := &models.Job{
		ID:         jobID,
		Type:       "email",
		Priority:   "high",
		Status:     "pending",
		CreatedAt:  time.Now(),
		RetryCount: 1,
	}

	return job, nil
}

// GetHealthStatus returns overall system health
func (s *DashboardService) GetHealthStatus() (map[string]interface{}, error) {
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"services":  make(map[string]interface{}),
	}

	// Mock service health
	health["services"].(map[string]interface{})["job_service"] = map[string]interface{}{
		"status": "healthy",
	}
	health["services"].(map[string]interface{})["worker_service"] = map[string]interface{}{
		"status": "healthy",
	}
	health["services"].(map[string]interface{})["scheduler_service"] = map[string]interface{}{
		"status": "healthy",
	}
	health["services"].(map[string]interface{})["notification_service"] = map[string]interface{}{
		"status": "healthy",
	}

	return health, nil
}
