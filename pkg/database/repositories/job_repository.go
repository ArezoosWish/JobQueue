package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"smart-job-queue/pkg/database/connections"
	"smart-job-queue/pkg/database/models"
)

// JobRepository handles database operations for jobs
type JobRepository struct {
	db     *connections.PostgresConnection
	logger *zap.Logger
}

// NewJobRepository creates a new job repository
func NewJobRepository(db *connections.PostgresConnection, logger *zap.Logger) *JobRepository {
	return &JobRepository{
		db:     db,
		logger: logger,
	}
}

// Create creates a new job
func (r *JobRepository) Create(ctx context.Context, jobCreate *models.JobCreate) (*models.Job, error) {
	query := `
		INSERT INTO jobs (
			job_id, type, priority, status, payload, metadata, config,
			scheduled_at, timeout, max_retries, retry_delay, retry_backoff,
			dependencies, tags, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW(), NOW()
		) RETURNING *
	`

	job := &models.Job{}
	err := r.db.QueryRowContext(ctx, query,
		jobCreate.JobID,
		jobCreate.Type,
		jobCreate.Priority,
		models.JobStatusPending,
		jobCreate.Payload,
		jobCreate.Metadata,
		jobCreate.Config,
		jobCreate.ScheduledAt,
		jobCreate.Timeout,
		jobCreate.MaxRetries,
		jobCreate.RetryDelay,
		jobCreate.RetryBackoff,
		jobCreate.Dependencies,
		jobCreate.Tags,
	).Scan(
		&job.ID, &job.JobID, &job.Type, &job.Priority, &job.Status,
		&job.Payload, &job.Metadata, &job.Config, &job.ScheduledAt,
		&job.StartedAt, &job.CompletedAt, &job.Timeout, &job.RetryCount,
		&job.MaxRetries, &job.RetryDelay, &job.RetryBackoff,
		&job.Dependencies, &job.DependenciesCompleted, &job.WorkerID,
		&job.WorkerName, &job.Result, &job.Error, &job.Progress,
		&job.ProgressMessage, &job.Tags, &job.CreatedAt, &job.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	r.logger.Info("Job created",
		zap.String("job_id", job.JobID),
		zap.String("type", string(job.Type)),
		zap.String("status", string(job.Status)),
	)

	return job, nil
}

// GetByID retrieves a job by its ID
func (r *JobRepository) GetByID(ctx context.Context, id string) (*models.Job, error) {
	query := `SELECT * FROM jobs WHERE job_id = $1`

	job := &models.Job{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&job.ID, &job.JobID, &job.Type, &job.Priority, &job.Status,
		&job.Payload, &job.Metadata, &job.Config, &job.ScheduledAt,
		&job.StartedAt, &job.CompletedAt, &job.Timeout, &job.RetryCount,
		&job.MaxRetries, &job.RetryDelay, &job.RetryBackoff,
		&job.Dependencies, &job.DependenciesCompleted, &job.WorkerID,
		&job.WorkerName, &job.Result, &job.Error, &job.Progress,
		&job.ProgressMessage, &job.Tags, &job.CreatedAt, &job.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job not found: %s", id)
		}
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	return job, nil
}

// Update updates a job
func (r *JobRepository) Update(ctx context.Context, jobID string, update *models.JobUpdate) (*models.Job, error) {
	// Build dynamic query based on provided fields
	queryParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if update.Status != nil {
		queryParts = append(queryParts, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *update.Status)
		argIndex++
	}

	if update.Payload != nil {
		queryParts = append(queryParts, fmt.Sprintf("payload = $%d", argIndex))
		args = append(args, *update.Payload)
		argIndex++
	}

	if update.Metadata != nil {
		queryParts = append(queryParts, fmt.Sprintf("metadata = $%d", argIndex))
		args = append(args, *update.Metadata)
		argIndex++
	}

	if update.Config != nil {
		queryParts = append(queryParts, fmt.Sprintf("config = $%d", argIndex))
		args = append(args, *update.Config)
		argIndex++
	}

	if update.ScheduledAt != nil {
		queryParts = append(queryParts, fmt.Sprintf("scheduled_at = $%d", argIndex))
		args = append(args, *update.ScheduledAt)
		argIndex++
	}

	if update.StartedAt != nil {
		queryParts = append(queryParts, fmt.Sprintf("started_at = $%d", argIndex))
		args = append(args, *update.StartedAt)
		argIndex++
	}

	if update.CompletedAt != nil {
		queryParts = append(queryParts, fmt.Sprintf("completed_at = $%d", argIndex))
		args = append(args, *update.CompletedAt)
		argIndex++
	}

	if update.Timeout != nil {
		queryParts = append(queryParts, fmt.Sprintf("timeout = $%d", argIndex))
		args = append(args, *update.Timeout)
		argIndex++
	}

	if update.RetryCount != nil {
		queryParts = append(queryParts, fmt.Sprintf("retry_count = $%d", argIndex))
		args = append(args, *update.RetryCount)
		argIndex++
	}

	if update.MaxRetries != nil {
		queryParts = append(queryParts, fmt.Sprintf("max_retries = $%d", argIndex))
		args = append(args, *update.MaxRetries)
		argIndex++
	}

	if update.RetryDelay != nil {
		queryParts = append(queryParts, fmt.Sprintf("retry_delay = $%d", argIndex))
		args = append(args, *update.RetryDelay)
		argIndex++
	}

	if update.RetryBackoff != nil {
		queryParts = append(queryParts, fmt.Sprintf("retry_backoff = $%d", argIndex))
		args = append(args, *update.RetryBackoff)
		argIndex++
	}

	if update.Dependencies != nil {
		queryParts = append(queryParts, fmt.Sprintf("dependencies = $%d", argIndex))
		args = append(args, *update.Dependencies)
		argIndex++
	}

	if update.DependenciesCompleted != nil {
		queryParts = append(queryParts, fmt.Sprintf("dependencies_completed = $%d", argIndex))
		args = append(args, *update.DependenciesCompleted)
		argIndex++
	}

	if update.WorkerID != nil {
		queryParts = append(queryParts, fmt.Sprintf("worker_id = $%d", argIndex))
		args = append(args, *update.WorkerID)
		argIndex++
	}

	if update.WorkerName != nil {
		queryParts = append(queryParts, fmt.Sprintf("worker_name = $%d", argIndex))
		args = append(args, *update.WorkerName)
		argIndex++
	}

	if update.Result != nil {
		queryParts = append(queryParts, fmt.Sprintf("result = $%d", argIndex))
		args = append(args, *update.Result)
		argIndex++
	}

	if update.Error != nil {
		queryParts = append(queryParts, fmt.Sprintf("error = $%d", argIndex))
		args = append(args, *update.Error)
		argIndex++
	}

	if update.Progress != nil {
		queryParts = append(queryParts, fmt.Sprintf("progress = $%d", argIndex))
		args = append(args, *update.Progress)
		argIndex++
	}

	if update.ProgressMessage != nil {
		queryParts = append(queryParts, fmt.Sprintf("progress_message = $%d", argIndex))
		args = append(args, *update.ProgressMessage)
		argIndex++
	}

	if update.Tags != nil {
		queryParts = append(queryParts, fmt.Sprintf("tags = $%d", argIndex))
		args = append(args, *update.Tags)
		argIndex++
	}

	if len(queryParts) == 0 {
		return r.GetByID(ctx, jobID)
	}

	// Add updated_at and WHERE clause
	queryParts = append(queryParts, "updated_at = NOW()")
	args = append(args, jobID)

	query := fmt.Sprintf(`
		UPDATE jobs 
		SET %s 
		WHERE job_id = $%d 
		RETURNING *
	`, strings.Join(queryParts, ", "), argIndex)

	job := &models.Job{}
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&job.ID, &job.JobID, &job.Type, &job.Priority, &job.Status,
		&job.Payload, &job.Metadata, &job.Config, &job.ScheduledAt,
		&job.StartedAt, &job.CompletedAt, &job.Timeout, &job.RetryCount,
		&job.MaxRetries, &job.RetryDelay, &job.RetryBackoff,
		&job.Dependencies, &job.DependenciesCompleted, &job.WorkerID,
		&job.WorkerName, &job.Result, &job.Error, &job.Progress,
		&job.ProgressMessage, &job.Tags, &job.CreatedAt, &job.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job not found: %s", jobID)
		}
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	r.logger.Info("Job updated",
		zap.String("job_id", job.JobID),
		zap.String("status", string(job.Status)),
	)

	return job, nil
}

// List retrieves jobs based on filters
func (r *JobRepository) List(ctx context.Context, filter *models.JobFilter) ([]*models.Job, error) {
	query := `SELECT * FROM jobs WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, *filter.Type)
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, *filter.Priority)
		argIndex++
	}

	if filter.WorkerID != nil {
		query += fmt.Sprintf(" AND worker_id = $%d", argIndex)
		args = append(args, *filter.WorkerID)
		argIndex++
	}

	if len(filter.Tags) > 0 {
		query += fmt.Sprintf(" AND tags && $%d", argIndex)
		args = append(args, filter.Tags)
		argIndex++
	}

	if filter.DependenciesCompleted != nil {
		query += fmt.Sprintf(" AND dependencies_completed = $%d", argIndex)
		args = append(args, *filter.DependenciesCompleted)
		argIndex++
	}

	if filter.CreatedAfter != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, *filter.CreatedAfter)
		argIndex++
	}

	if filter.CreatedBefore != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, *filter.CreatedBefore)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit != nil {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, *filter.Limit)
		argIndex++
	}

	if filter.Offset != nil {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, *filter.Offset)
		argIndex++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*models.Job
	for rows.Next() {
		job := &models.Job{}
		err := rows.Scan(
			&job.ID, &job.JobID, &job.Type, &job.Priority, &job.Status,
			&job.Payload, &job.Metadata, &job.Config, &job.ScheduledAt,
			&job.StartedAt, &job.CompletedAt, &job.Timeout, &job.RetryCount,
			&job.MaxRetries, &job.RetryDelay, &job.RetryBackoff,
			&job.Dependencies, &job.DependenciesCompleted, &job.WorkerID,
			&job.WorkerName, &job.Result, &job.Error, &job.Progress,
			&job.ProgressMessage, &job.Tags, &job.CreatedAt, &job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

// GetNextJob retrieves the next available job for a worker
func (r *JobRepository) GetNextJob(ctx context.Context, workerID string, supportedJobTypes []models.JobType, maxPriority models.JobPriority) (*models.Job, error) {
	query := `
		SELECT * FROM jobs 
		WHERE status = 'pending' 
		AND priority <= $1 
		AND type = ANY($2) 
		AND dependencies_completed = true
		AND (scheduled_at IS NULL OR scheduled_at <= NOW())
		ORDER BY priority DESC, created_at ASC 
		LIMIT 1 
		FOR UPDATE SKIP LOCKED
	`

	// Convert JobType slice to string slice
	jobTypeStrings := make([]string, len(supportedJobTypes))
	for i, jobType := range supportedJobTypes {
		jobTypeStrings[i] = string(jobType)
	}

	job := &models.Job{}
	err := r.db.QueryRowContext(ctx, query, maxPriority, jobTypeStrings).Scan(
		&job.ID, &job.JobID, &job.Type, &job.Priority, &job.Status,
		&job.Payload, &job.Metadata, &job.Config, &job.ScheduledAt,
		&job.StartedAt, &job.CompletedAt, &job.Timeout, &job.RetryCount,
		&job.MaxRetries, &job.RetryDelay, &job.RetryBackoff,
		&job.Dependencies, &job.DependenciesCompleted, &job.WorkerID,
		&job.WorkerName, &job.Result, &job.Error, &job.Progress,
		&job.ProgressMessage, &job.Tags, &job.CreatedAt, &job.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No jobs available
		}
		return nil, fmt.Errorf("failed to get next job: %w", err)
	}

	return job, nil
}

// GetStats retrieves job statistics
func (r *JobRepository) GetStats(ctx context.Context) (*models.JobStats, error) {
	query := `
		SELECT 
			COUNT(*) as total_jobs,
			COUNT(*) FILTER (WHERE status = 'pending') as pending_jobs,
			COUNT(*) FILTER (WHERE status = 'running') as running_jobs,
			COUNT(*) FILTER (WHERE status = 'completed') as completed_jobs,
			COUNT(*) FILTER (WHERE status = 'failed') as failed_jobs,
			COUNT(*) FILTER (WHERE status = 'cancelled') as cancelled_jobs,
			AVG(EXTRACT(EPOCH FROM (completed_at - started_at))) as avg_execution_time,
			(CASE 
				WHEN COUNT(*) FILTER (WHERE status IN ('completed', 'failed', 'cancelled')) > 0 
				THEN (COUNT(*) FILTER (WHERE status = 'completed')::float / 
					  COUNT(*) FILTER (WHERE status IN ('completed', 'failed', 'cancelled'))::float) * 100
				ELSE 0 
			END) as success_rate
		FROM jobs
	`

	stats := &models.JobStats{}
	var avgExecTime *float64

	err := r.db.QueryRowContext(ctx, query).Scan(
		&stats.TotalJobs, &stats.PendingJobs, &stats.RunningJobs,
		&stats.CompletedJobs, &stats.FailedJobs, &stats.CancelledJobs,
		&avgExecTime, &stats.SuccessRate,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get job stats: %w", err)
	}

	if avgExecTime != nil {
		duration := time.Duration(*avgExecTime * float64(time.Second))
		stats.AverageExecutionTime = &duration
	}

	// Get jobs by type
	typeQuery := `
		SELECT type, COUNT(*) 
		FROM jobs 
		GROUP BY type
	`
	typeRows, err := r.db.QueryContext(ctx, typeQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobs by type: %w", err)
	}
	defer typeRows.Close()

	stats.JobsByType = make(map[models.JobType]int64)
	for typeRows.Next() {
		var jobType string
		var count int64
		if err := typeRows.Scan(&jobType, &count); err != nil {
			return nil, fmt.Errorf("failed to scan job type stats: %w", err)
		}
		stats.JobsByType[models.JobType(jobType)] = count
	}

	// Get jobs by priority
	priorityQuery := `
		SELECT priority, COUNT(*) 
		FROM jobs 
		GROUP BY priority
	`
	priorityRows, err := r.db.QueryContext(ctx, priorityQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobs by priority: %w", err)
	}
	defer priorityRows.Close()

	stats.JobsByPriority = make(map[models.JobPriority]int64)
	for priorityRows.Next() {
		var priority string
		var count int64
		if err := priorityRows.Scan(&priority, &count); err != nil {
			return nil, fmt.Errorf("failed to scan job priority stats: %w", err)
		}
		stats.JobsByPriority[models.JobPriority(priority)] = count
	}

	return stats, nil
}

// Delete deletes a job
func (r *JobRepository) Delete(ctx context.Context, jobID string) error {
	query := `DELETE FROM jobs WHERE job_id = $1`

	result, err := r.db.ExecContext(ctx, query, jobID)
	if err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("job not found: %s", jobID)
	}

	r.logger.Info("Job deleted", zap.String("job_id", jobID))
	return nil
}
