package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"

	"smart-job-queue/pkg/database/models"
	"smart-job-queue/pkg/database/repositories"
	"smart-job-queue/pkg/messaging/nats"
)

// JobScheduler manages job scheduling and execution
type JobScheduler struct {
	jobRepo       *repositories.JobRepository
	natsConn      *nats.Connection
	logger        *zap.Logger
	cronScheduler *cron.Cron
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
	mu            sync.RWMutex
	isRunning     bool
	entries       map[string]cron.EntryID
}

// ScheduledJob represents a scheduled job configuration
type ScheduledJob struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	CronExpr    string             `json:"cron_expr"`
	JobType     models.JobType     `json:"job_type"`
	Priority    models.JobPriority `json:"priority"`
	Payload     models.JSONB       `json:"payload"`
	Enabled     bool               `json:"enabled"`
	NextRun     *time.Time         `json:"next_run,omitempty"`
	LastRun     *time.Time         `json:"last_run,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// NewJobScheduler creates a new job scheduler
func NewJobScheduler(jobRepo *repositories.JobRepository, natsConn *nats.Connection, logger *zap.Logger) *JobScheduler {
	ctx, cancel := context.WithCancel(context.Background())

	scheduler := &JobScheduler{
		jobRepo:       jobRepo,
		natsConn:      natsConn,
		logger:        logger,
		cronScheduler: cron.New(cron.WithSeconds()),
		ctx:           ctx,
		cancel:        cancel,
		entries:       make(map[string]cron.EntryID),
	}

	return scheduler
}

// Start starts the job scheduler
func (js *JobScheduler) Start() error {
	js.mu.Lock()
	defer js.mu.Unlock()

	if js.isRunning {
		return fmt.Errorf("job scheduler is already running")
	}

	js.logger.Info("Starting job scheduler")

	// Start the cron scheduler
	js.cronScheduler.Start()

	// Load existing scheduled jobs from database
	if err := js.loadScheduledJobs(); err != nil {
		js.logger.Error("Failed to load scheduled jobs", zap.Error(err))
		// Don't fail startup, continue with empty scheduler
	}

	// Start dependency checker
	js.wg.Add(1)
	go js.dependencyChecker()

	js.isRunning = true
	js.logger.Info("Job scheduler started successfully")

	return nil
}

// Stop stops the job scheduler gracefully
func (js *JobScheduler) Stop(ctx context.Context) error {
	js.mu.Lock()
	defer js.mu.Unlock()

	if !js.isRunning {
		return nil
	}

	js.logger.Info("Stopping job scheduler...")

	// Cancel context to stop dependency checker
	js.cancel()

	// Stop cron scheduler
	stopCtx := js.cronScheduler.Stop()

	// Wait for cron scheduler to stop
	select {
	case <-stopCtx.Done():
		js.logger.Info("Cron scheduler stopped")
	case <-ctx.Done():
		js.logger.Warn("Job scheduler shutdown timed out")
	}

	// Wait for dependency checker to stop
	done := make(chan struct{})
	go func() {
		js.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		js.logger.Info("Dependency checker stopped")
	case <-ctx.Done():
		js.logger.Warn("Dependency checker shutdown timed out")
	}

	js.isRunning = false
	js.logger.Info("Job scheduler stopped")

	return nil
}

// ScheduleJob schedules a new job
func (js *JobScheduler) ScheduleJob(scheduledJob *ScheduledJob) error {
	js.mu.Lock()
	defer js.mu.Unlock()

	if !js.isRunning {
		return fmt.Errorf("job scheduler is not running")
	}

	// Validate cron expression
	if _, err := cron.ParseStandard(scheduledJob.CronExpr); err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}

	// Add job to cron scheduler
	entryID, err := js.cronScheduler.AddFunc(scheduledJob.CronExpr, func() {
		js.executeScheduledJob(scheduledJob)
	})
	if err != nil {
		return fmt.Errorf("failed to add job to scheduler: %w", err)
	}

	js.entries[scheduledJob.ID] = entryID
	js.logger.Info("Scheduled job",
		zap.String("job_id", scheduledJob.ID),
		zap.String("name", scheduledJob.Name),
		zap.String("cron_expr", scheduledJob.CronExpr),
	)

	return nil
}

// UnscheduleJob removes a scheduled job
func (js *JobScheduler) UnscheduleJob(jobID string) error {
	js.mu.Lock()
	defer js.mu.Unlock()

	entryID, exists := js.entries[jobID]
	if !exists {
		return fmt.Errorf("scheduled job not found: %s", jobID)
	}

	js.cronScheduler.Remove(entryID)
	delete(js.entries, jobID)

	js.logger.Info("Unscheduled job", zap.String("job_id", jobID))
	return nil
}

// executeScheduledJob executes a scheduled job
func (js *JobScheduler) executeScheduledJob(scheduledJob *ScheduledJob) {
	js.logger.Info("Executing scheduled job",
		zap.String("job_id", scheduledJob.ID),
		zap.String("name", scheduledJob.Name),
		zap.String("type", string(scheduledJob.JobType)),
	)

	// Create job
	jobCreate := &models.JobCreate{
		Type:     scheduledJob.JobType,
		Priority: scheduledJob.Priority,
		Payload:  scheduledJob.Payload,
		Tags:     models.StringArray{"scheduled", scheduledJob.ID},
	}

	job, err := js.jobRepo.Create(js.ctx, jobCreate)
	if err != nil {
		js.logger.Error("Failed to create scheduled job",
			zap.String("job_id", scheduledJob.ID),
			zap.Error(err),
		)
		return
	}

	// Publish scheduled job executed event
	event := map[string]interface{}{
		"scheduled_job_id": scheduledJob.ID,
		"job_id":           job.JobID,
		"name":             scheduledJob.Name,
		"type":             scheduledJob.JobType,
		"priority":         scheduledJob.Priority,
		"timestamp":        time.Now(),
	}

	eventData, _ := json.Marshal(event)
	if err := js.natsConn.Publish("scheduler.job.executed", eventData); err != nil {
		js.logger.Error("Failed to publish scheduled job executed event", zap.Error(err))
	}

	js.logger.Info("Scheduled job executed successfully",
		zap.String("scheduled_job_id", scheduledJob.ID),
		zap.String("job_id", job.JobID),
	)
}

// loadScheduledJobs loads scheduled jobs from database
func (js *JobScheduler) loadScheduledJobs() error {
	// This would load scheduled jobs from the database
	// For now, we'll create some example scheduled jobs
	exampleJobs := []*ScheduledJob{
		{
			ID:          "daily-cleanup",
			Name:        "Daily File Cleanup",
			Description: "Clean up temporary files daily",
			CronExpr:    "0 2 * * *", // 2 AM daily
			JobType:     models.JobTypeFileCleanup,
			Priority:    models.JobPriorityLow,
			Payload: models.JSONB{
				"paths": []string{"/tmp", "/var/tmp"},
			},
			Enabled:   true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:          "hourly-backup",
			Name:        "Hourly Data Backup",
			Description: "Create hourly data backup",
			CronExpr:    "0 * * * *", // Every hour
			JobType:     models.JobTypeDataExport,
			Priority:    models.JobPriorityHigh,
			Payload: models.JSONB{
				"query":  "SELECT * FROM important_data",
				"format": "json",
			},
			Enabled:   true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	for _, job := range exampleJobs {
		if err := js.ScheduleJob(job); err != nil {
			js.logger.Error("Failed to schedule job",
				zap.String("job_id", job.ID),
				zap.Error(err),
			)
		}
	}

	return nil
}

// dependencyChecker checks for jobs with completed dependencies
func (js *JobScheduler) dependencyChecker() {
	defer js.wg.Done()

	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
	defer ticker.Stop()

	js.logger.Info("Dependency checker started")

	for {
		select {
		case <-js.ctx.Done():
			js.logger.Info("Dependency checker stopping")
			return
		case <-ticker.C:
			js.checkDependencies()
		}
	}
}

// checkDependencies checks for jobs with completed dependencies
func (js *JobScheduler) checkDependencies() {
	// Get jobs with dependencies that are not completed
	pendingStatus := models.JobStatusPending
	filter := &models.JobFilter{
		DependenciesCompleted: &[]bool{false}[0],
		Status:                &pendingStatus,
	}

	jobs, err := js.jobRepo.List(js.ctx, filter)
	if err != nil {
		js.logger.Error("Failed to get jobs with dependencies", zap.Error(err))
		return
	}

	for _, job := range jobs {
		if js.checkJobDependencies(job) {
			// Update job to mark dependencies as completed
			update := &models.JobUpdate{
				DependenciesCompleted: &[]bool{true}[0],
			}

			if _, err := js.jobRepo.Update(js.ctx, job.JobID, update); err != nil {
				js.logger.Error("Failed to update job dependencies",
					zap.String("job_id", job.JobID),
					zap.Error(err),
				)
			} else {
				js.logger.Info("Job dependencies completed",
					zap.String("job_id", job.JobID),
				)

				// Publish dependency completed event
				event := map[string]interface{}{
					"job_id":    job.JobID,
					"timestamp": time.Now(),
				}

				eventData, _ := json.Marshal(event)
				if err := js.natsConn.Publish("scheduler.dependencies.completed", eventData); err != nil {
					js.logger.Error("Failed to publish dependency completed event", zap.Error(err))
				}
			}
		}
	}
}

// checkJobDependencies checks if all dependencies for a job are completed
func (js *JobScheduler) checkJobDependencies(job *models.Job) bool {
	if len(job.Dependencies) == 0 {
		return true
	}

	for _, depJobID := range job.Dependencies {
		depJob, err := js.jobRepo.GetByID(js.ctx, depJobID)
		if err != nil {
			js.logger.Error("Failed to get dependency job",
				zap.String("job_id", job.JobID),
				zap.String("dependency_job_id", depJobID),
				zap.Error(err),
			)
			return false
		}

		if !depJob.Status.IsTerminal() || depJob.Status == models.JobStatusFailed {
			return false
		}
	}

	return true
}

// GetStats returns scheduler statistics
func (js *JobScheduler) GetStats() map[string]interface{} {
	js.mu.RLock()
	defer js.mu.RUnlock()

	entries := js.cronScheduler.Entries()
	activeJobs := 0
	for _, entry := range entries {
		if entry.Next.After(time.Now()) {
			activeJobs++
		}
	}

	return map[string]interface{}{
		"is_running":  js.isRunning,
		"total_jobs":  len(js.entries),
		"active_jobs": activeJobs,
		"next_run":    js.getNextRunTime(),
		"last_run":    js.getLastRunTime(),
	}
}

// getNextRunTime returns the next scheduled run time
func (js *JobScheduler) getNextRunTime() *time.Time {
	entries := js.cronScheduler.Entries()
	if len(entries) == 0 {
		return nil
	}

	var nextRun *time.Time
	for _, entry := range entries {
		if nextRun == nil || entry.Next.Before(*nextRun) {
			nextRun = &entry.Next
		}
	}

	return nextRun
}

// getLastRunTime returns the last run time
func (js *JobScheduler) getLastRunTime() *time.Time {
	entries := js.cronScheduler.Entries()
	if len(entries) == 0 {
		return nil
	}

	var lastRun *time.Time
	for _, entry := range entries {
		if lastRun == nil || entry.Prev.After(*lastRun) {
			lastRun = &entry.Prev
		}
	}

	return lastRun
}
