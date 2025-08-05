package pool

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"smart-job-queue/config"
	"smart-job-queue/pkg/database/models"
	"smart-job-queue/pkg/database/repositories"
	"smart-job-queue/pkg/messaging/nats"
	"smart-job-queue/services/job-worker/processors"
)

// WorkerPool manages a pool of workers for job processing
type WorkerPool struct {
	config    *config.WorkerConfig
	jobRepo   *repositories.JobRepository
	natsConn  *nats.Connection
	logger    *zap.Logger
	workers   []*Worker
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	mu        sync.RWMutex
	isRunning bool
	processor *processors.JobProcessor
}

// Worker represents a single worker in the pool
type Worker struct {
	id        int
	pool      *WorkerPool
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	logger    *zap.Logger
	isRunning bool
	mu        sync.RWMutex
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(config *config.WorkerConfig, jobRepo *repositories.JobRepository, natsConn *nats.Connection, logger *zap.Logger) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &WorkerPool{
		config:   config,
		jobRepo:  jobRepo,
		natsConn: natsConn,
		logger:   logger,
		ctx:      ctx,
		cancel:   cancel,
		workers:  make([]*Worker, 0, config.PoolSize),
	}

	// Initialize job processor
	pool.processor = processors.NewJobProcessor(logger)

	return pool
}

// Start starts the worker pool
func (wp *WorkerPool) Start() error {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	if wp.isRunning {
		return fmt.Errorf("worker pool is already running")
	}

	wp.logger.Info("Starting worker pool", zap.Int("pool_size", wp.config.PoolSize))

	// Create workers
	for i := 0; i < wp.config.PoolSize; i++ {
		worker := wp.createWorker(i)
		wp.workers = append(wp.workers, worker)
	}

	// Start all workers
	for _, worker := range wp.workers {
		worker.Start()
	}

	wp.isRunning = true
	wp.logger.Info("Worker pool started successfully")

	return nil
}

// Stop stops the worker pool gracefully
func (wp *WorkerPool) Stop(ctx context.Context) error {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	if !wp.isRunning {
		return nil
	}

	wp.logger.Info("Stopping worker pool...")

	// Cancel the context to stop all workers
	wp.cancel()

	// Wait for all workers to stop
	done := make(chan struct{})
	go func() {
		wp.wg.Wait()
		close(done)
	}()

	// Wait for either context cancellation or all workers to stop
	select {
	case <-ctx.Done():
		wp.logger.Warn("Worker pool shutdown timed out")
	case <-done:
		wp.logger.Info("All workers stopped successfully")
	}

	wp.isRunning = false
	return nil
}

// createWorker creates a new worker
func (wp *WorkerPool) createWorker(id int) *Worker {
	ctx, cancel := context.WithCancel(wp.ctx)

	worker := &Worker{
		id:     id,
		pool:   wp,
		ctx:    ctx,
		cancel: cancel,
		logger: wp.logger.With(zap.Int("worker_id", id)),
	}

	return worker
}

// Start starts the worker
func (w *Worker) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.isRunning {
		return
	}

	w.isRunning = true
	w.pool.wg.Add(1)

	go w.run()
	w.logger.Info("Worker started")
}

// Stop stops the worker
func (w *Worker) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.isRunning {
		return
	}

	w.cancel()
	w.isRunning = false
	w.logger.Info("Worker stopped")
}

// run is the main worker loop
func (w *Worker) run() {
	defer w.pool.wg.Done()

	w.logger.Info("Worker running")

	for {
		select {
		case <-w.ctx.Done():
			w.logger.Info("Worker shutting down")
			return
		default:
			// Try to get a job
			if err := w.processJob(); err != nil {
				w.logger.Error("Error processing job", zap.Error(err))
				// Wait a bit before trying again
				time.Sleep(time.Second)
			}
		}
	}
}

// processJob processes a single job
func (w *Worker) processJob() error {
	// Get next available job
	job, err := w.pool.jobRepo.GetNextJob(w.ctx, fmt.Sprintf("worker-%d", w.id), []models.JobType{
		models.JobTypeImageResize,
		models.JobTypeEmailBatch,
		models.JobTypeDataExport,
		models.JobTypeMLInference,
		models.JobTypeWebhookCall,
		models.JobTypeFileCleanup,
		models.JobTypeCustom,
	}, models.JobPriorityLow)
	if err != nil {
		// No jobs available, this is not an error
		return nil
	}

	w.logger.Info("Processing job",
		zap.String("job_id", job.JobID),
		zap.String("job_type", string(job.Type)),
		zap.String("priority", string(job.Priority)),
	)

	// Update job status to running
	now := time.Now()
	status := models.JobStatusRunning
	update := &models.JobUpdate{
		Status:    &status,
		StartedAt: &now,
		WorkerID:  &job.ID,
	}

	updatedJob, err := w.pool.jobRepo.Update(w.ctx, job.JobID, update)
	if err != nil {
		w.logger.Error("Failed to update job status to running", zap.Error(err))
		return err
	}

	// Publish job started event
	w.publishJobEvent("job.started", updatedJob)

	// Process the job
	result, err := w.processJobWithRetry(updatedJob)
	if err != nil {
		w.logger.Error("Job processing failed",
			zap.String("job_id", job.JobID),
			zap.Error(err),
		)

		// Update job status to failed
		errorMsg := err.Error()
		failedStatus := models.JobStatusFailed
		failedUpdate := &models.JobUpdate{
			Status:      &failedStatus,
			Error:       &errorMsg,
			CompletedAt: &now,
		}

		if _, updateErr := w.pool.jobRepo.Update(w.ctx, job.JobID, failedUpdate); updateErr != nil {
			w.logger.Error("Failed to update job status to failed", zap.Error(updateErr))
		}

		// Publish job failed event
		w.publishJobEvent("job.failed", updatedJob)
		return err
	}

	// Update job status to completed
	completedStatus := models.JobStatusCompleted
	completedUpdate := &models.JobUpdate{
		Status:      &completedStatus,
		Result:      &result,
		CompletedAt: &now,
	}

	if _, err := w.pool.jobRepo.Update(w.ctx, job.JobID, completedUpdate); err != nil {
		w.logger.Error("Failed to update job status to completed", zap.Error(err))
		return err
	}

	// Publish job completed event
	w.publishJobEvent("job.completed", updatedJob)

	w.logger.Info("Job completed successfully",
		zap.String("job_id", job.JobID),
		zap.String("job_type", string(job.Type)),
	)

	return nil
}

// processJobWithRetry processes a job with retry logic
func (w *Worker) processJobWithRetry(job *models.Job) (models.JSONB, error) {
	var lastErr error
	maxRetries := w.pool.config.MaxRetries

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			w.logger.Info("Retrying job",
				zap.String("job_id", job.JobID),
				zap.Int("attempt", attempt),
				zap.Int("max_retries", maxRetries),
			)

			// Wait before retry (exponential backoff)
			retryDelay := w.pool.config.RetryDelay
			if attempt > 1 {
				// Exponential backoff: double the delay for each retry
				retryDelay = retryDelay * time.Duration(attempt)
			}
			time.Sleep(retryDelay)
		}

		// Process job with timeout
		ctx, cancel := context.WithTimeout(w.ctx, w.pool.config.JobTimeout)
		result, err := w.pool.processor.Process(ctx, job)
		cancel()

		if err == nil {
			return result, nil
		}

		lastErr = err
		w.logger.Warn("Job processing attempt failed",
			zap.String("job_id", job.JobID),
			zap.Int("attempt", attempt+1),
			zap.Error(err),
		)

		// Update retry count
		retryCount := attempt + 1
		update := &models.JobUpdate{
			RetryCount: &retryCount,
		}
		if _, updateErr := w.pool.jobRepo.Update(w.ctx, job.JobID, update); updateErr != nil {
			w.logger.Error("Failed to update retry count", zap.Error(updateErr))
		}
	}

	return nil, fmt.Errorf("job failed after %d attempts: %w", maxRetries+1, lastErr)
}

// publishJobEvent publishes a job event to NATS
func (w *Worker) publishJobEvent(eventType string, job *models.Job) {
	event := map[string]interface{}{
		"job_id":    job.JobID,
		"type":      job.Type,
		"priority":  job.Priority,
		"status":    job.Status,
		"worker_id": fmt.Sprintf("worker-%d", w.id),
		"timestamp": time.Now(),
	}

	eventData, err := json.Marshal(event)
	if err != nil {
		w.logger.Error("Failed to marshal job event", zap.Error(err))
		return
	}

	if err := w.pool.natsConn.Publish(eventType, eventData); err != nil {
		w.logger.Error("Failed to publish job event", zap.Error(err))
	}
}

// GetStats returns worker pool statistics
func (wp *WorkerPool) GetStats() map[string]interface{} {
	wp.mu.RLock()
	defer wp.mu.RUnlock()

	activeWorkers := 0
	for _, worker := range wp.workers {
		worker.mu.RLock()
		if worker.isRunning {
			activeWorkers++
		}
		worker.mu.RUnlock()
	}

	return map[string]interface{}{
		"total_workers":  len(wp.workers),
		"active_workers": activeWorkers,
		"is_running":     wp.isRunning,
		"pool_size":      wp.config.PoolSize,
		"max_retries":    wp.config.MaxRetries,
		"job_timeout":    wp.config.JobTimeout.String(),
		"retry_delay":    wp.config.RetryDelay.String(),
		"retry_backoff":  "exponential",
		"grace_period":   wp.config.GracePeriod.String(),
	}
}
